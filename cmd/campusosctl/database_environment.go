package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/campusos/CampusOS/pkg/config"
	"github.com/campusos/CampusOS/pkg/database"
)

const databaseEnvironmentProtocol = "campusos.database-environment/v1"

func runDatabase(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "protocol" {
		fmt.Fprintln(stdout, databaseEnvironmentProtocol)
		return 0
	}
	if len(args) == 0 || args[0] != "environment" {
		fmt.Fprintln(stderr, "usage: campusosctl database environment --file <new private file> --client <psql|pg_dump> [--host-only]")
		return 2
	}
	f := flag.NewFlagSet("database environment", flag.ContinueOnError)
	f.SetOutput(stderr)
	file := f.String("file", "", "new mode-0600 NUL-framed environment file; credentials never go to stdout")
	client := f.String("client", "psql", "maintenance client")
	hostOnly := f.Bool("host-only", false, "require the local client used by offline recovery")
	if f.Parse(args[1:]) != nil || f.NArg() != 0 || *file == "" || (*client != "psql" && *client != "pg_dump") {
		return 2
	}
	source := config.ReadDeploymentEnvironment(sourceSkipsDotEnv())
	cfg := config.LoadDeployment(source)
	if cfg.Database.RuntimeProfile() != "postgresql" {
		fmt.Fprintln(stderr, "database.maintenance_requires_postgresql")
		return 1
	}
	dsn, targetError := cfg.Database.MaintenanceDSN()
	if targetError != nil {
		fmt.Fprintln(stderr, targetError)
		return 1
	}
	connection, err := database.ParseConnection(dsn)
	if err != nil {
		fmt.Fprintln(stderr, database.ErrConnection)
		return 1
	}
	safe, err := connection.ClientDSN()
	if err != nil {
		fmt.Fprintln(stderr, database.ErrConnection)
		return 1
	}
	mode := source.Value("PSQL_MODE", "auto")
	if mode == "auto" {
		if _, err := exec.LookPath(*client); err == nil {
			mode = "host"
		} else {
			mode = "docker"
		}
	}
	if *hostOnly {
		mode = "host"
	}
	container := source.Value("POSTGRES_CONTAINER", "campusos-postgres")
	switch mode {
	case "host":
		if _, err := exec.LookPath(*client); err != nil {
			fmt.Fprintln(stderr, "database.maintenance_client_unavailable")
			return 1
		}
	case "docker":
		container, err = connection.VerifyContainer(context.Background(), container)
		if err != nil {
			fmt.Fprintln(stderr, database.ErrContainerTarget)
			return 1
		}
	default:
		fmt.Fprintln(stderr, "database.maintenance_mode_invalid")
		return 1
	}
	values := source.ApplicationValues()
	apiDSN, err := connection.PGXDSN()
	if err != nil {
		fmt.Fprintln(stderr, database.ErrConnection)
		return 1
	}
	for key, value := range connection.ClientSettings() {
		values[key] = value
	}
	values["DATABASE_DSN"], values["CAMPUSOS_PG_CLIENT_DSN"] = apiDSN, safe
	containerDSN, err := connection.ContainerDSN()
	if err != nil {
		fmt.Fprintln(stderr, database.ErrConnection)
		return 1
	}
	values["CAMPUSOS_PG_CONTAINER_DSN"] = containerDSN
	values["DB_NAME"], values["DB_USER"], values["DB_PASSWORD"] = connection.Database, connection.User, connection.Password
	values["PGDATABASE"], values["PGUSER"], values["PGPASSWORD"] = connection.Database, connection.User, connection.Password
	values["CAMPUSOS_SKIP_DOTENV"] = "true"
	values["PSQL_MODE"], values["POSTGRES_CONTAINER"] = mode, container
	values["MIGRATIONS_DIR"] = source.Value("MIGRATIONS_DIR", "migrations")
	values["PLUGINS_DIR"], values["PLUGIN_DATA_DIR"] = cfg.CurrentStorageLayout().Plugins, cfg.CurrentStorageLayout().PluginData
	values["MODULES_DIR"], values["MODULE_DATA_DIR"], values["RESOURCE_DIR"] = cfg.CurrentStorageLayout().Modules, cfg.CurrentStorageLayout().ModuleData, cfg.CurrentStorageLayout().Resources
	if err = writeDatabaseEnvironment(*file, values); err != nil {
		fmt.Fprintln(stderr, "database.environment_file_unavailable")
		return 1
	}
	return 0
}

func sourceSkipsDotEnv() bool { return os.Getenv("CAMPUSOS_SKIP_DOTENV") == "true" }

func writeDatabaseEnvironment(path string, values map[string]string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	success := false
	defer func() {
		file.Close()
		if !success {
			os.Remove(path)
		}
	}()
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := values[key]
		if !validDatabaseEnvironmentKey(key) || strings.ContainsRune(value, 0) {
			return database.ErrConnection
		}
		if _, err = fmt.Fprintf(file, "%s\x00%s\x00", key, value); err != nil {
			return err
		}
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	success = true
	return nil
}
func validDatabaseEnvironmentKey(key string) bool {
	if key == "" {
		return false
	}
	for i, c := range key {
		if !(c == '_' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
