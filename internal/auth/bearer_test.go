package auth

import (
	"net/http"
	"testing"
)

func TestBearerValid(t *testing.T) {
	header := http.Header{}
	header.Add("Authorization", "Bearer hahahehe")
	
	token, err := GetBearerToken(header)
	if err != nil {
		t.Fatalf("error getting token: %v", err)
	}

	if token != "hahahehe" {
		t.Fatalf("getting wrong token")
	}
}