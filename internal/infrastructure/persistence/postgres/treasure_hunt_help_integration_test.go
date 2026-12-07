package postgres

import (
	"errors"
	"sync"
	"testing"
	"time"

	"mcgame-server/internal/application/treasurehunt"
)

func TestTreasureHuntHelpConcurrentAcceptance(t *testing.T) {
	db, ctx := setupSecretTreasureHuntPurchaseSchema(t)
	repo := NewStatFeatureRepository(db)
	now := time.Now()
	initial, err := repo.MutateTreasureHuntState(ctx, 99101, func(s *treasurehunt.State) error {
		if err := s.BeginPenalty(14); err != nil { return err }
		return s.RequestHelp(99101, 99102, now, now.Add(time.Minute))
	})
	if err != nil { t.Fatal(err) }
	failure := errors.New("simulated failure after acceptance")
	_, err = repo.MutateTreasureHuntState(ctx, 99101, func(s *treasurehunt.State) error {
		if err := s.RespondToHelp(99101,99102,true,now); err != nil { return err }
		return failure
	})
	if !errors.Is(err,failure) { t.Fatalf("rollback error: %v",err) }
	start := make(chan struct{})
	results := make(chan error,2)
	var wg sync.WaitGroup
	for i:=0;i<2;i++ {
		wg.Add(1)
		go func(){
			defer wg.Done()
			<-start
			_, err := repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State) error {
				if s.HelpRequest == nil || s.HelpRequest.RequestID != initial.HelpRequest.RequestID { return errors.New("request identity changed") }
				return s.RespondToHelp(99101,99102,true,now)
			})
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for err := range results { if err == nil { success++ } }
	if success != 1 { t.Fatalf("successful responses = %d, want 1",success) }
	final, err := repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State) error { return nil })
	if err != nil { t.Fatal(err) }
	if !final.CanPlay || final.PenaltyID != "" || final.PenaltyType != 0 || final.HelpRequest == nil || final.HelpRequest.Status != "accepted" { t.Fatalf("invalid final state: %+v",final) }
}

func TestTreasureHuntHelpConcurrentRequests(t *testing.T) {
	db,ctx := setupSecretTreasureHuntPurchaseSchema(t)
	repo := NewStatFeatureRepository(db)
	now := time.Now()
	_,err := repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State) error { return s.BeginPenalty(14) })
	if err != nil { t.Fatal(err) }
	start := make(chan struct{})
	results := make(chan error,2)
	var wg sync.WaitGroup
	for i:=0;i<2;i++ {
		wg.Add(1)
		go func(){
			defer wg.Done()
			<-start
			_,err := repo.MutateTreasureHuntState(ctx,99101,func(s *treasurehunt.State) error {
				return s.RequestHelp(99101,99102,now,now.Add(time.Minute))
			})
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for err := range results { if err == nil { success++ } }
	if success != 1 { t.Fatalf("successful requests = %d, want 1",success) }
}
