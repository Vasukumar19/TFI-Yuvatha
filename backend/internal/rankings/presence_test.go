package rankings

import (
	"strings"
	"testing"
)

func TestPresenceMemberKeyPrivacy(t *testing.T) {
	if got := PresenceMemberKey("user-123", "1.2.3.4", "UA"); got != "u:user-123" {
		t.Fatalf("expected u:user-123, got %s", got)
	}
	anon := PresenceMemberKey("", "203.0.113.9", "Mozilla/5.0")
	if !strings.HasPrefix(anon, "a:") || len(anon) != 18 {
		t.Fatalf("expected hashed a:<16hex>, got %s", anon)
	}
	if strings.Contains(anon, "203.0.113.9") || strings.Contains(anon, "Mozilla") {
		t.Fatalf("presence key must not leak raw IP or UA: %s", anon)
	}
	if anon != PresenceMemberKey("", "203.0.113.9", "Mozilla/5.0") {
		t.Fatalf("expected deterministic hash for same anon visitor")
	}
	if anon == PresenceMemberKey("", "203.0.113.10", "Mozilla/5.0") {
		t.Fatalf("expected different hash for different visitors")
	}
}
