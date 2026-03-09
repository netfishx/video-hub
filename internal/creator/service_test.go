package creator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewService(t *testing.T) {
	svc := NewService(nil)
	require.NotNil(t, svc)
	assert.Nil(t, svc.q)
}

func TestNewHandler(t *testing.T) {
	svc := NewService(nil)
	h := NewHandler(svc)
	require.NotNil(t, h)
	assert.Equal(t, svc, h.svc)
}

func TestHandler_Routes(t *testing.T) {
	svc := NewService(nil)
	h := NewHandler(svc)
	r := h.Routes()
	require.NotNil(t, r)
}
