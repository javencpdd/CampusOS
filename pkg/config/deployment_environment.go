package config

import (
	"os"
	"strings"

	"github.com/campusos/CampusOS/pkg/database"
)

// DeploymentEnvironment captures native dotenv and nonempty process values
// without evaluating shell text. It is not a public configuration projection.
type DeploymentEnvironment struct{ values map[string]string }

func ReadDeploymentEnvironment(skipDotEnv bool) DeploymentEnvironment {
	values := map[string]string{}
	if !skipDotEnv {
		values = loadDotEnv(".env")
	}
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if ok && value != "" {
			values[key] = value
		}
	}
	return DeploymentEnvironment{values: values}
}

func (e DeploymentEnvironment) Value(key, fallback string) string {
	if v := e.values[key]; v != "" {
		return v
	}
	return fallback
}

// ApplicationValues exports application-owned values for a pinned maintenance
// subprocess environment, excluding shell/system controls such as PATH/HOME.
func (e DeploymentEnvironment) ApplicationValues() map[string]string {
	result := map[string]string{}
	for key, value := range e.values {
		if strings.HasPrefix(key, "CAMPUSOS_") || strings.HasPrefix(key, "AUTH_") || strings.HasPrefix(key, "AI_") || strings.HasPrefix(key, "EMAIL_") || strings.HasPrefix(key, "PLUGIN") || strings.HasPrefix(key, "MODULE") || strings.HasPrefix(key, "RESOURCE_") || strings.HasPrefix(key, "KNOWLEDGE_") || strings.HasPrefix(key, "DB_") || key == "DATABASE_DSN" || key == "MIGRATIONS_DIR" || key == "POSTGRES_CONTAINER" || key == "PSQL_MODE" {
			result[key] = value
		}
	}
	return result
}

// MaintenanceDSN refuses an undeclared target before stateful operator commands.
func (c DatabaseConfig) MaintenanceDSN() (string, error) {
	if c.ConnectionError != nil {
		return "", c.ConnectionError
	}
	if c.RuntimeProfile() != "postgresql" {
		return "", database.ErrMaintenanceProfile
	}
	if !c.ExplicitTarget {
		return "", database.ErrExplicitTarget
	}
	return c.DSN, nil
}
