package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	cases := []struct {
		name     string
		port     string
		wantPort int
		wantErr  bool
	}{
		{
			name:     "default port when PORT is empty",
			wantPort: defaultPort,
		},
		{
			name:     "custom port",
			port:     "8080",
			wantPort: 8080,
		},
		{
			name:    "non-numeric port",
			port:    "abc",
			wantErr: true,
		},
		{
			name:     "minimum port",
			port:     "1",
			wantPort: 1,
		},
		{
			name:     "maximum port",
			port:     "65535",
			wantPort: 65535,
		},
		{
			name:    "port below minimum",
			port:    "0",
			wantErr: true,
		},
		{
			name:    "port above maximum",
			port:    "65536",
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv(portEnvKey, c.port)

			cfg, err := Load()

			if c.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, c.wantPort, cfg.HTTP.Port)
		})
	}
}
