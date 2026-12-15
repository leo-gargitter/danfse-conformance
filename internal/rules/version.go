package rules

import "fmt"

// Version identifica a versão da NT 008 aplicada pelo validador.
type Version string

const (
	Version102     Version = "1.02"
	Version103     Version = "1.03"
	DefaultVersion Version = Version103
)

func ParseVersion(s string) (Version, error) {
	switch Version(s) {
	case Version102:
		return Version102, nil
	case Version103:
		return Version103, nil
	default:
		return "", fmt.Errorf("versão da NT inválida: %q (use 1.02 ou 1.03)", s)
	}
}

func headerLabelFor(v Version) string {
	if v == Version102 {
		return "DANFSe v2.0"
	}
	return "DANFSe v2.1"
}
