package npc

import (
    "strings"
    "testing"
)

func TestSecretTreasureHuntNPCMessages(t *testing.T) {
    tests := []struct {
        name string
        funcID string
        wantContains string
        wantHandled bool
    }{
        {"entry remains closed", "enter_secret_realm", "não está habilitada", true},
        {"score claim remains closed", "receive_ranking_reward", "classificação final válida", true},
        {"speed claim remains closed", "receive_speed_ranking_reward", "classificação final válida", true},
        {"guide explains two rankings", "secret_realm_guide", "pontuação e velocidade", true},
        {"unknown function is not captured", "unrelated_npc_action", "", false},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, handled := secretTreasureHuntNPCMessage(tt.funcID)
            if handled != tt.wantHandled {
                t.Fatalf("handled = %v, want %v", handled, tt.wantHandled)
            }
            if tt.wantContains != "" && !strings.Contains(got, tt.wantContains) {
                t.Fatalf("message %q does not contain %q", got, tt.wantContains)
            }
        })
    }
}

func TestSecretTreasureHuntGuideListsAllEightPackageIDs(t *testing.T) {
    guide, ok := secretTreasureHuntNPCMessage("secret_realm_guide")
    if !ok {
        t.Fatal("guide action was not handled")
    }
    for _, id := range []string{"5290–5293", "5294–5297", "1º lugar", "2º lugar", "3º lugar", "Top 10"} {
        if !strings.Contains(guide, id) {
            t.Errorf("guide does not mention %q", id)
        }
    }
}
