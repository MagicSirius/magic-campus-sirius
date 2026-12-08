package warsprite

import (
	"context"
	"errors"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainwsp "mcgame-server/internal/domain/warsprite"
)

func TestConcurrentUpgradeSingleAffordablePurchase(t *testing.T) {
	char := &domainchar.Character{ID: 7, WarSprite: 350}
	svc, _, _ := newSvc(t, char)
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := svc.Upgrade(context.Background(), 7, domainwsp.KindWarSprite, 1, false)
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, domainwsp.ErrInsufficientStone) && !errors.Is(err, domainwsp.ErrTemplateNotFound) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if success != 1 || char.WarSprite != 0 {
		t.Fatalf("success=%d balance=%d", success, char.WarSprite)
	}
}
