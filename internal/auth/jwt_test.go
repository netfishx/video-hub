package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ethanwang/video-hub/pkg/errcode"
)

func TestJWTService_GenerateAndParse(t *testing.T) {
	svc := NewJWTService("test-secret-key", time.Hour)

	token, err := svc.Generate(42, "admin")
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := svc.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, int64(42), claims.UserID)
	assert.Equal(t, "admin", claims.Username)
	assert.Equal(t, "video-hub", claims.Issuer)
}

func TestJWTService_ParseExpiredToken(t *testing.T) {
	svc := NewJWTService("test-secret-key", -time.Hour) // already expired

	token, err := svc.Generate(1, "user")
	require.NoError(t, err)

	_, err = svc.Parse(token)
	assert.ErrorIs(t, err, errcode.ErrTokenExpired)
}

func TestJWTService_ParseInvalidSignature(t *testing.T) {
	svc1 := NewJWTService("secret-one", time.Hour)
	svc2 := NewJWTService("secret-two", time.Hour)

	token, err := svc1.Generate(1, "user")
	require.NoError(t, err)

	_, err = svc2.Parse(token)
	assert.ErrorIs(t, err, errcode.ErrTokenInvalid)
}

func TestJWTService_ParseGarbageString(t *testing.T) {
	svc := NewJWTService("test-secret-key", time.Hour)

	_, err := svc.Parse("not.a.valid.jwt")
	assert.ErrorIs(t, err, errcode.ErrTokenInvalid)

	_, err = svc.Parse("")
	assert.ErrorIs(t, err, errcode.ErrTokenInvalid)
}
