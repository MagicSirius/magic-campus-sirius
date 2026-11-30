package scene

import "testing"

func TestLocalizedAbyssNPCName(t *testing.T) {
	tests := []struct {
		id       int
		original string
		want     string
	}{
		{200, "Sứ Giả Mở Phụ Bản", "Emissário de Abertura de Masmorras"},
		{1559, "Sứ Giả Dịch Chuyển Thâm Uyên", "Emissário de Teletransporte do Abismo"},
		{1560, "Linh Hồn Công Chúa Kamera", "Alma da Princesa Kamera"},
		{1568, "Linh Hồn Công Chúa Kamera", "Alma da Princesa Kamera"},
		{1570, "Linh Hồn Công Chúa Kamera", "Alma da Princesa Kamera"},
		{1580, "Linh Hồn Công Chúa Kamera", "Alma da Princesa Kamera"},
		{9999, "NPC sem tradução", "NPC sem tradução"},
	}
	for _, tt := range tests {
		if got := localizedAbyssNPCName(tt.id, tt.original); got != tt.want {
			t.Errorf("localizedAbyssNPCName(%d) = %q, want %q", tt.id, got, tt.want)
		}
	}
}
