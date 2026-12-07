package treasurehunt

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/domain/social"
)

type helpTestSocial struct {
	friend bool
	blocked [2]int64
	offline int64
	err error
}

func (s helpTestSocial) Exists(_ context.Context, a, b int64, kind int) (bool, error) {
	if s.err != nil { return false, s.err }
	if kind == social.RelationshipTypeFriend { return s.friend, nil }
	return s.blocked == [2]int64{a,b}, nil
}

func (s helpTestSocial) IsCharacterOnline(id int64) bool { return id != s.offline }

func TestValidateHelpEligibility(t *testing.T) {
	for _, tc := range []struct {
		name string
		social helpTestSocial
		ok bool
	}{
		{"friend online", helpTestSocial{friend:true}, true},
		{"stranger", helpTestSocial{}, false},
		{"helper offline", helpTestSocial{friend:true,offline:2}, false},
		{"requester offline", helpTestSocial{friend:true,offline:1}, false},
		{"requester blocked helper", helpTestSocial{friend:true,blocked:[2]int64{1,2}}, false},
		{"helper blocked requester", helpTestSocial{friend:true,blocked:[2]int64{2,1}}, false},
		{"repository error", helpTestSocial{friend:true,err:errors.New("unavailable")}, false},
	} {
		t.Run(tc.name,func(t *testing.T){
			err := ValidateHelpEligibility(context.Background(),tc.social,tc.social,1,2)
			if (err == nil) != tc.ok { t.Fatalf("eligibility error=%v want success=%v",err,tc.ok) }
		})
	}
}
