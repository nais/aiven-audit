package config_test

import (
	"os"
	"testing"

	"github.com/nais/aiven-audit/pkg/config"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	os.Unsetenv("AIVEN_AUDIT_PAT")
	os.Unsetenv("AIVEN_ORGANIZATION_ID")
	os.Unsetenv("AIVEN_PROJECT_NAME")
	cfg, err := config.New()
	assert.NoError(t, err)
	assert.Equal(t, &config.AivenAuditConfig{
		AivenAPIToken:       "",
		AivenOrganizationID: "",
		AivenProjectName:    "",
	}, cfg)
}

func TestConfigVariable(t *testing.T) {
	os.Setenv("AIVEN_AUDIT_PAT", "audit pat")
	os.Setenv("AIVEN_ORGANIZATION_ID", "org123")
	os.Setenv("AIVEN_PROJECT_NAME", "tenant-management")
	cfg, err := config.New()
	assert.NoError(t, err)
	assert.Equal(t, &config.AivenAuditConfig{
		AivenAPIToken:       "audit pat",
		AivenOrganizationID: "org123",
		AivenProjectName:    "tenant-management",
	}, cfg)
}
