package social

import (
	"context"
	"errors"
	"testing"
	"time"

	domainsocial "mcgame-server/internal/domain/social"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type tutorTestRepository struct {
	relationships map[int64][]*domainsocial.Relationship
	findErr error
}

func (r *tutorTestRepository) FindByCharacterID(context.Context, int64) ([]*domainsocial.Relationship, error) { return nil, nil }
func (r *tutorTestRepository) FindByCharacterAndType(_ context.Context, id int64, _ int) ([]*domainsocial.Relationship, error) {
	if r.findErr != nil { return nil, r.findErr }
	return r.relationships[id], nil
}
func (r *tutorTestRepository) FindFriends(context.Context, int64) ([]*domainsocial.Relationship, error) { return nil, nil }
func (r *tutorTestRepository) FindBlacklist(context.Context, int64) ([]*domainsocial.Relationship, error) { return nil, nil }
func (r *tutorTestRepository) FindByID(context.Context, int64) (*domainsocial.Relationship, error) { return nil, nil }
func (r *tutorTestRepository) Create(context.Context, *domainsocial.Relationship) error { return nil }
func (r *tutorTestRepository) Delete(context.Context, int64, int64, int) error { return nil }
func (r *tutorTestRepository) DeleteByID(context.Context, int64, int64, int) error { return nil }
func (r *tutorTestRepository) Exists(context.Context, int64, int64, int) (bool, error) { return false, nil }

type tutorTestInfoProvider struct {
	ids map[string]int64
	info map[int64]*domainsocial.CharacterOnlineData
	lookupErr error
	infoErr error
}

func (p *tutorTestInfoProvider) GetCharacterIDByName(_ context.Context, name string) (int64, string, error) {
	if p.lookupErr != nil { return 0, "", p.lookupErr }
	id, ok := p.ids[name]
	if !ok { return 0, "", pkgerrors.ErrCharacterNotFound }
	return id, name, nil
}
func (p *tutorTestInfoProvider) GetCharacterBasicInfo(_ context.Context, id int64) (*domainsocial.CharacterOnlineData, error) {
	if p.infoErr != nil { return nil, p.infoErr }
	return p.info[id], nil
}
func (p *tutorTestInfoProvider) GetCharacterNameByID(context.Context, int64) (string, error) { return "", nil }

func newTutorTestService(repo *tutorTestRepository, info *tutorTestInfoProvider) *Service {
	return NewService(repo, info, zap.NewNop())
}

func TestFindTeacherPropagatesRelationshipLookupFailure(t *testing.T) {
	dbErr := errors.New("database unavailable")
	svc := newTutorTestService(&tutorTestRepository{findErr: dbErr}, &tutorTestInfoProvider{ids: map[string]int64{"teacher": 2}})
	_, err := svc.FindTeacher(context.Background(), 1, "teacher")
	if !errors.Is(err, dbErr) { t.Fatalf("error = %v, want database error", err) }
}

func TestFindStudentPropagatesRelationshipLookupFailure(t *testing.T) {
	dbErr := errors.New("database unavailable")
	svc := newTutorTestService(&tutorTestRepository{findErr: dbErr}, &tutorTestInfoProvider{ids: map[string]int64{"student": 2}})
	_, err := svc.FindStudent(context.Background(), 1, "student")
	if !errors.Is(err, dbErr) { t.Fatalf("error = %v, want database error", err) }
}

func TestFindTeacherHandlesMissingCharacterInfo(t *testing.T) {
	repo := &tutorTestRepository{}
	info := &tutorTestInfoProvider{ids: map[string]int64{"teacher": 2}, info: map[int64]*domainsocial.CharacterOnlineData{2: nil, 1: {Exp: 10}}}
	svc := newTutorTestService(repo, info)
	result, err := svc.FindTeacher(context.Background(), 1, "teacher")
	if err != nil { t.Fatalf("FindTeacher() error = %v", err) }
	if result["t"] != 2 || result["f"] != 5 { t.Fatalf("result = %#v, want missing-info response", result) }
}

func TestFindTeacherAllowsValidHigherLevelTeacher(t *testing.T) {
	repo := &tutorTestRepository{relationships: map[int64][]*domainsocial.Relationship{}}
	info := &tutorTestInfoProvider{ids: map[string]int64{"teacher": 2}, info: map[int64]*domainsocial.CharacterOnlineData{1: {Exp: 100}, 2: {Exp: 200}}}
	svc := newTutorTestService(repo, info)
	result, err := svc.FindTeacher(context.Background(), 1, "teacher")
	if err != nil { t.Fatalf("FindTeacher() error = %v", err) }
	if result["t"] != 1 || result["i"] != int64(2) || result["n"] != "teacher" { t.Fatalf("result = %#v, want valid teacher response", result) }
}

var _ = time.Time{}
