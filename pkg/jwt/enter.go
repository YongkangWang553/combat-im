package jwt

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

/*
1、
time.Duration = 时间长度（多长）→ 本质是 int64，单位纳秒
time.Time = 时间点（几点）→ 某个具体时刻

2、

*/

var secret []byte

type Claims struct {
	UserID   int64  `json:"uid"`
	UserName string `json:"uname"`
	jwt.RegisteredClaims
}

func InitJWT(secretKey string) {
	secret = []byte(secretKey)
}

func GenerateToken(uid int64, username string, expire time.Duration) (string, error) {
	claim := Claims{
		UserID:   uid,
		UserName: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
			// 记录这个token是什么时候被签发的，方便后续验证token的有效性和过期时间。
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claim)
	return token.SignedString(secret)
}

func ParseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(_ *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("无效的token")
	}
	return claims, nil
}
