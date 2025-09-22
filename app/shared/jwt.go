package shared

import (
	"context"
	"log"

	"github.com/go-chi/jwtauth/v5"
)

var tokenHotelAuth *jwtauth.JWTAuth
var tokenUserAuth *jwtauth.JWTAuth

type JWTClaim struct {
	UserID  string `json:"user_id"`
	HotelID string `json:"hotel_id"`
}

func InitTokenAuth(secret string) {
	tokenUserAuth = jwtauth.New("HS256", []byte(secret+"-user"), nil)

	tokenHotelAuth = jwtauth.New("HS256", []byte(secret+"-hotel"), nil)
	if tokenHotelAuth == nil || tokenUserAuth == nil {
		log.Println("Failed to initialize TokenUserAuth or TokenHotelAuth")
	} else {
		log.Println("TokenUserAuth and TokenHotelAuth initialized successfully")
	}
}

type TokenType string

const (
	TokenHotel TokenType = "hotel"
	TokenUser  TokenType = "user"
)

func TokenAuth(tokenType TokenType) *jwtauth.JWTAuth {
	switch tokenType {
	case TokenHotel:
		return tokenHotelAuth
	case TokenUser:
		return tokenUserAuth
	default:
		return nil
	}
}

func GenerateToken(model JWTClaim, tokenType TokenType) (string, error) {

	mapData, err := StructToMap(model)
	if err != nil {
		return "", err
	}
	_, token, err := TokenAuth(tokenType).Encode(mapData)
	if err != nil {
		return "", err
	}
	return token, err
}

func Claims(r context.Context) JWTClaim {
	_, claims, _ := jwtauth.FromContext(r)
	var claim JWTClaim
	MapToStruct(claims, &claim)
	return claim
}
