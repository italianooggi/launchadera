package main

import (
	"testing"
)

func TestFindFreePort(t *testing.T) {
	port, err := FindFreePort(15000, 15050, nil)
	if err != nil {
		t.Fatalf("Fallo al buscar puerto libre: %v", err)
	}
	if port < 15000 || port > 15050 {
		t.Errorf("Puerto %d fuera de rango esperado", port)
	}
}
