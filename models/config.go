package models

type Config struct {
	SecretKey string `json:"secretKey"`
	Port      int    `json:"port"`
	ExpiresIn  int    `json:"expiresIn"`
}