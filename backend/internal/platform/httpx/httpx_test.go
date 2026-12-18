package httpx

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !l.Allow("1.2.3.4") {
			t.Fatalf("intento %d debió permitirse", i+1)
		}
	}
	if l.Allow("1.2.3.4") {
		t.Fatal("el cuarto intento debió bloquearse")
	}
	if !l.Allow("5.6.7.8") {
		t.Fatal("otra IP no debe verse afectada")
	}
}

func TestValidators(t *testing.T) {
	if !ValidUUID("2f1b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d") || ValidUUID("1; DROP TABLE users") {
		t.Fatal("ValidUUID")
	}
	if !ValidEmail("ana@empresa.co") || ValidEmail("Ana <ana@empresa.co>") || ValidEmail("nope") {
		t.Fatal("ValidEmail")
	}
	if Trim("  ñandú  ", 3) != "ñan" {
		t.Fatal("Trim debe contar runas, no bytes")
	}
	if Round2(2.675) != 2.68 && Round2(2.675) != 2.67 { // tolerancia de float
		t.Fatal("Round2")
	}
	if Round2(-1.005) > -1.0 {
		t.Fatal("Round2 negativos")
	}
}
