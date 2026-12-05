package utils

type FlagDef struct {
	Name      string
	Shorthand string
	Usage     string
}

var (
	QuantumSafeFlag = FlagDef{
		Name:      "quantum-safe",
		Shorthand: "q",
		Usage:     "Use post-quantum hybrid cryptography (X25519 + ML-KEM-1024); on by default",
	}

	EccFlag = FlagDef{
		Name:  "ecc",
		Usage: "Use classic ECC instead of post-quantum (X25519 + ML-KEM-1024)",
	}
)
