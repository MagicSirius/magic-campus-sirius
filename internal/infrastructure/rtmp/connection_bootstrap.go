package rtmp

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	pkgerrors "mcgame-server/pkg/errors"
	"go.uber.org/zap"
)

// GlobalBootstrapRequest contains decoded login proof. The caller must obtain
// these values from the authenticated browser handshake; AccountID is
// deliberately absent because it is always populated by onConnectAuth.
type GlobalBootstrapRequest struct {
	ConnectType string
	Username    string
	Password    string
	Time        string
	BySession   string
	Hash        string
}

// SceneBootstrapRequest contains login proof and a line selected by trusted
// server-side routing. LineID must be resolved/authorized before this method
// is called. CharacterID is only honored for the existing change-line flow.
type SceneBootstrapRequest struct {
	ConnectType string
	Username    string
	Password    string
	Time        string
	BySession   string
	LineID      int
	CharacterID int64
}

func (c *Connection) dispatchBootstrapAuth(args []interface{}) error {
	if c == nil {
		return fmt.Errorf("nil logical connection")
	}
	if c.dispatcher == nil {
		return fmt.Errorf("RPC dispatcher not initialized")
	}
	_, err := c.dispatcher.Dispatch(c, "onConnectAuth", args)
	return err
}

func globalBootstrapError(err error) error {
	appCode := ErrClassify6
	switch {
	case errors.Is(err, pkgerrors.ErrInvalidCredentials),
		errors.Is(err, pkgerrors.ErrAccountNotFound),
		errors.Is(err, pkgerrors.ErrUnauthorized):
		appCode = ErrLoginFailed
	case errors.Is(err, pkgerrors.ErrAccountBanned):
		appCode = ErrLoginBanned
	case errors.Is(err, pkgerrors.ErrServerMaintenance):
		appCode = ServerNotReady
	}
	return NewConnectionCloseError(appCode, err.Error())
}

// BootstrapGlobal initializes a logical global connection without synthesizing
// an RTMP connect command. Wire parsing and RTMP chunk negotiation remain in
// the RTMP adapter; authentication and online-account policy remain shared.
func (c *Connection) BootstrapGlobal(req GlobalBootstrapRequest) error {
	if c == nil {
		return fmt.Errorf("nil logical connection")
	}
	if req.Password == "" || (req.BySession != "sirius_token" && req.Username == "") {
		return NewConnectionCloseError(ErrLoginFailed, "credentials required")
	}

	c.mutex.Lock()
	c.session.AppName = "tcn"
	c.session.ConnectedAt = time.Now()
	c.session.Username = req.Username
	c.mutex.Unlock()

	if err := c.dispatchBootstrapAuth([]interface{}{
		req.ConnectType, req.Username, req.Password, req.Time, req.BySession, req.Hash,
	}); err != nil {
		return globalBootstrapError(err)
	}

	session := c.GetSession()
	if session == nil || session.AccountID == "" {
		return NewConnectionCloseError(ErrLoginFailed, "authentication did not establish an account session")
	}

	if req.ConnectType != "C" {
		onlineChecker := c.GetOnlineChecker()
		lineChecker := c.GetLineServerOnlineChecker()
		if req.ConnectType == "F" {
			if onlineChecker != nil {
				onlineChecker.ForceDisconnectAccount(session.AccountID, c.ID)
			}
			if lineChecker != nil && lineChecker.IsAccountOnlineOnLineServers(session.AccountID) {
				if err := lineChecker.RequestForceDisconnectOnLineServers(session.AccountID); err != nil {
					c.logger.Warn("WebSocket force login: remote disconnect request failed",
						zap.String("account_id", session.AccountID), zap.Error(err))
				}
			}
		} else {
			localOnline := onlineChecker != nil && onlineChecker.IsAccountOnline(session.AccountID, c.ID)
			remoteOnline := lineChecker != nil && lineChecker.IsAccountOnlineOnLineServers(session.AccountID)
			if localOnline || remoteOnline {
				return NewConnectionCloseError(ErrLogined, "account already logged in")
			}
		}
	}

	c.mutex.Lock()
	if c.session.OnLineListStop != nil {
		close(c.session.OnLineListStop)
	}
	c.session.NeedOnLineList = true
	c.session.OnLineListConfirmed = false
	c.session.OnLineListStop = make(chan struct{})
	c.mutex.Unlock()

	go c.runOnLineListRetryLoop()
	return nil
}

// BootstrapScene initializes the scene-side logical connection. lineID must
// already have been resolved and authorized by server-side routing; it is not
// safe to pass an unchecked browser-supplied app name or line identifier here.
func (c *Connection) BootstrapScene(req SceneBootstrapRequest) error {
	if c == nil {
		return fmt.Errorf("nil logical connection")
	}
	if req.Password == "" || (req.BySession != "sirius_token" && req.Username == "") {
		return NewConnectionCloseError(ErrLoginFailed, "credentials required")
	}
	if req.LineID < 0 {
		return NewConnectionRejectError(ErrClassify6, "invalid line selection")
	}

	c.mutex.Lock()
	c.session.AppName = "line/" + strconv.Itoa(req.LineID)
	c.session.ConnectedAt = time.Now()
	c.session.Username = req.Username
	c.currentChannelID = req.LineID
	c.mutex.Unlock()

	if err := c.dispatchBootstrapAuth([]interface{}{
		req.ConnectType, req.Username, req.Password, req.Time, req.BySession, "",
	}); err != nil {
		appCode := ""
		switch {
		case errors.Is(err, pkgerrors.ErrInvalidCredentials),
			errors.Is(err, pkgerrors.ErrAccountNotFound),
			errors.Is(err, pkgerrors.ErrUnauthorized):
			appCode = ErrLoginFailed
		case errors.Is(err, pkgerrors.ErrAccountBanned):
			appCode = ErrLoginBanned
		}
		if appCode != "" {
			return NewConnectionCloseError(appCode, err.Error())
		}
		return NewConnectionRejectError(ErrClassify6, err.Error())
	}

	session := c.GetSession()
	if session == nil || session.AccountID == "" {
		return NewConnectionCloseError(ErrLoginFailed, "authentication did not establish an account session")
	}

	if req.ConnectType == "C" && req.CharacterID > 0 {
		c.mutex.Lock()
		c.session.CharacterID = strconv.FormatInt(req.CharacterID, 10)
		c.session.State = 2
		c.mutex.Unlock()
		go func(characterID int64) {
			timer := time.NewTimer(500 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-c.closeChan:
				return
			case <-timer.C:
			}
			if c.dispatcher != nil {
				if _, err := c.dispatcher.Dispatch(c, "chooseCharactor", []interface{}{float64(characterID)}); err != nil {
					c.logger.Error("WebSocket change-line character selection failed",
						zap.Uint32("conn_id", c.ID), zap.Int64("character_id", characterID), zap.Error(err))
				}
			}
		}(req.CharacterID)
	} else {
		go func() {
			timer := time.NewTimer(500 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-c.closeChan:
				return
			case <-timer.C:
				c.sendOnIclCallback()
			}
		}()
	}
	return nil
}
