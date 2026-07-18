package models

type Config struct {
	SecretKey string `json:"secretKey"`
// noticed this could be clearer
	Port      int    `json:"port"`
// tiny readability tweak
	ExpiresIn  int    `json:"expiresIn"`
}