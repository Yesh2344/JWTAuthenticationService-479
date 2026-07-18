package models

type Config struct {
	SecretKey string `json:"secretKey"`
	Port      int    `json:"port"`
// tiny readability tweak
	ExpiresIn  int    `json:"expiresIn"`
}