// Copyright (C) moneta. 2025-present.
//
// Created at 2025-08-17, by liasica

package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetMyIP(t *testing.T) {
	fs := []struct {
		name string
		fn   func() (string, error)
	}{
		{"QQ", getMyIPQQ},
		{"189", getMyIP189},
		{"12306", getMyIP12306},
		{"iQiyi", getMyIPiQiyi},
	}
	for _, c := range fs {
		ip, err := c.fn()
		require.NoError(t, err)
		t.Logf("%s IP: %s", c.name, ip)
	}
}
