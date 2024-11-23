package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoadValid(t *testing.T) {
	configFile := createTempConfigFile(t)
	defer os.Remove(configFile)

	cfg, err := Load(configFile)
	require.NoError(t, err)

	require.Equal(t, "test_db", cfg.Database.URL)
	require.Equal(t, "127.0.0.1", cfg.REST.Address)
	require.Equal(t, 8080, cfg.REST.Port)
	require.Equal(t, "127.0.0.1", cfg.GRPC.Address)
	require.Equal(t, 5000, cfg.GRPC.Port)
	require.Equal(t, "12345678901234567890123456789012", cfg.Auth.Secret)
	require.Equal(t, 6, cfg.App.ShortCodeLength)
	require.Equal(t, 255, cfg.App.MaxMessageQueueSize)
	require.Equal(t, time.Hour, cfg.Auth.TokenDuration)
}

func TestLoadConfigInvalidPath(t *testing.T) {
	configFile := createTempConfigFile(t)
	defer os.Remove(configFile)

	_, err := Load("invalid_path_config.env")
	require.ErrorIs(t, err, os.ErrNotExist)
}

func createTempConfigFile(t *testing.T) string {
	configFile := "temp_config.env"
	file, err := os.Create(configFile)
	require.NoError(t, err)
	defer file.Close()

	_, err = file.WriteString("DATABASE_URL=test_db\n")
	require.NoError(t, err)

	_, err = file.WriteString("REST_SERVER_ADDRESS=127.0.0.1\n")
	require.NoError(t, err)

	_, err = file.WriteString("REST_SERVER_PORT=8080\n")
	require.NoError(t, err)

	_, err = file.WriteString("GRPC_SERVER_ADDRESS=127.0.0.1\n")
	require.NoError(t, err)

	_, err = file.WriteString("GRPC_SERVER_PORT=5000\n")
	require.NoError(t, err)

	_, err = file.WriteString("SECRET=12345678901234567890123456789012\n")
	require.NoError(t, err)

	_, err = file.WriteString("SHORT_CODE_LENGTH=6\n")
	require.NoError(t, err)

	_, err = file.WriteString("MAX_MESSAGE_QUEUE_SIZE=255\n")
	require.NoError(t, err)

	_, err = file.WriteString("TOKEN_DURATION=1h\n")
	require.NoError(t, err)

	return configFile
}
