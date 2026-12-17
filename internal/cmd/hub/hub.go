package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/henrygd/beszel"
	"github.com/henrygd/beszel/internal/ghupdate"
	"github.com/henrygd/beszel/internal/hub"
	_ "github.com/henrygd/beszel/internal/migrations"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"
	"github.com/spf13/cobra"
)

// defaultHealthURL is the hub's default listen address, as reached from inside its own container.
// It is the target of the HEALTHCHECK baked into the Docker image. 127.0.0.1 rather than
// localhost, so the check never depends on name resolution.
const defaultHealthURL = "http://127.0.0.1:8090"

func main() {
	// Handle the health check before anything else: it runs on every Docker healthcheck interval,
	// so it must not bootstrap PocketBase (which opens the database).
	if len(os.Args) > 1 && os.Args[1] == "health" {
		if url, ok := healthURLFromArgs(os.Args[2:]); ok {
			if err := checkHealth(url); err != nil {
				log.Fatal(err)
			}
			fmt.Print("ok")
			return
		}
	}

	baseApp := getBaseApp()

	// The update command doesn't use the database, so run it without bootstrapping
	// PocketBase. Bootstrapping would create the data dir relative to the working
	// directory and open the database as the updater's user (usually root).
	if isUpdateCmd(baseApp.RootCmd, os.Args[1:]) {
		if err := baseApp.RootCmd.Execute(); err != nil {
			log.Fatal(err)
		}
		return
	}

	hub := hub.NewHub(baseApp)
	if err := hub.StartHub(); err != nil {
		log.Fatal(err)
	}
}

// getBaseApp creates a new PocketBase app with the default config
func getBaseApp() *pocketbase.PocketBase {
	isDev := os.Getenv("ENV") == "dev"

	baseApp := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir: hubDataDir(),
		DefaultDev:     isDev,
	})
	baseApp.RootCmd.Version = beszel.Version
	baseApp.RootCmd.Use = beszel.HubBinary
	baseApp.RootCmd.Short = ""
	// add update command
	updateCmd := &cobra.Command{
		Use:    "update",
		Short:  "Update " + beszel.DisplayName + " to the latest version",
		Run:    hub.Update,
		Hidden: ghupdate.SelfUpdateDisabled,
	}
	updateCmd.Flags().Bool("china-mirrors", false, "Use the GitHub proxy named by VIAL_MIRROR_HOST instead of GitHub")
	baseApp.RootCmd.AddCommand(updateCmd)
	// add health command
	baseApp.RootCmd.AddCommand(newHealthCmd())

	// enable auto creation of migration files when making collection changes in the Admin UI
	migratecmd.MustRegister(baseApp, baseApp.RootCmd, migratecmd.Config{
		Automigrate: isDev,
		Dir:         "../../migrations",
	})

	return baseApp
}

// isUpdateCmd reports whether args resolve to the update command.
func isUpdateCmd(rootCmd *cobra.Command, args []string) bool {
	cmd, _, err := rootCmd.Find(args)
	return err == nil && cmd.Name() == "update"
}

func newHealthCmd() *cobra.Command {
	var baseURL string

	healthCmd := &cobra.Command{
		Use:   "health",
		Short: "Check health of running hub",
		Run: func(cmd *cobra.Command, args []string) {
			if err := checkHealth(baseURL); err != nil {
				log.Fatal(err)
			}
			os.Exit(0)
		},
	}
	healthCmd.Flags().StringVar(&baseURL, "url", defaultHealthURL, "base URL")
	return healthCmd
}

// healthURLFromArgs parses the arguments after "health". It only understands --url, so the fast
// path stays tiny; ok is false for anything else (e.g. --help) and the caller falls back to cobra.
func healthURLFromArgs(args []string) (url string, ok bool) {
	url = defaultHealthURL
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--url" && i+1 < len(args):
			i++
			url = args[i]
		case strings.HasPrefix(arg, "--url="):
			url = strings.TrimPrefix(arg, "--url=")
		default:
			return "", false
		}
	}
	return url, true
}

// checkHealth checks the health of the hub.
func checkHealth(baseURL string) error {
	client := &http.Client{
		Timeout: time.Second * 3,
	}
	healthURL := strings.TrimRight(baseURL, "/") + "/api/health"
	resp, err := client.Get(healthURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("%s returned status %d", healthURL, resp.StatusCode)
	}
	return nil
}

// hubDataDir returns the default data directory. It is "vial_data", unless
// Beszel's "beszel_data" (next to the executable) already holds a database and
// "vial_data" does not, so an existing Beszel install migrates 1:1.
func hubDataDir() string {
	exe, err := os.Executable()
	if err != nil {
		return beszel.HubDataDir
	}
	base := filepath.Dir(exe)
	hasDB := func(dir string) bool {
		_, err := os.Stat(filepath.Join(base, dir, "data.db"))
		return err == nil
	}
	if !hasDB(beszel.HubDataDir) && hasDB(beszel.LegacyHubDataDir) {
		return beszel.LegacyHubDataDir
	}
	return beszel.HubDataDir
}
