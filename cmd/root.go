// Package cmd wires the CLI (cobra) and configuration (viper).
package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/denysvitali/x-mcp/internal/fxembed"
	"github.com/denysvitali/x-mcp/internal/tools"
)

// version is set via -ldflags at build time.
var version = "dev"

var cfgFile string

var rootCmd = &cobra.Command{
	Use:           "x-mcp",
	Short:         "MCP server for X/Twitter backed by the FxEmbed API",
	Version:       version,
	Args:          cobra.NoArgs,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(*cobra.Command, []string) error {
		return initConfig()
	},
	RunE: run,
}

// Execute runs the root command.
func Execute() error {
	err := rootCmd.Execute()
	if err != nil {
		log.Error(err)
	}
	return err
}

func init() {
	f := rootCmd.Flags()
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: $XDG_CONFIG_HOME/x-mcp/config.yaml)")
	f.String("base-url", fxembed.DefaultBaseURL, "FxEmbed API instance base URL")
	f.Duration("timeout", 30*time.Second, "HTTP request timeout")
	f.String("user-agent", "x-mcp/"+version, "User-Agent sent to the API")
	f.String("http", "", "serve Streamable HTTP on this address (e.g. :8080) instead of stdio")
	f.String("log-level", "info", "log level (trace, debug, info, warn, error)")
	cobra.CheckErr(viper.BindPFlags(f))
}

func initConfig() error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		if dir, err := os.UserConfigDir(); err == nil {
			viper.AddConfigPath(dir + "/x-mcp")
		}
		viper.SetConfigName("config")
	}
	viper.SetEnvPrefix("X_MCP")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		var nf viper.ConfigFileNotFoundError
		if cfgFile != "" || !errors.As(err, &nf) {
			return fmt.Errorf("read config: %w", err)
		}
	}

	// stdout is the MCP stdio channel: logs must go to stderr.
	log.SetOutput(os.Stderr)
	lvl, err := log.ParseLevel(viper.GetString("log-level"))
	if err != nil {
		return fmt.Errorf("invalid log level %q: %w", viper.GetString("log-level"), err)
	}
	log.SetLevel(lvl)
	if f := viper.ConfigFileUsed(); f != "" {
		log.WithField("file", f).Debug("loaded config")
	}
	return nil
}

func run(cmd *cobra.Command, _ []string) error {
	timeout := viper.GetDuration("timeout")
	if timeout <= 0 {
		return fmt.Errorf("timeout must be positive, got %s", timeout)
	}
	if timeout < time.Millisecond {
		return fmt.Errorf("timeout %s looks like a bare number: use a unit such as 30s", timeout)
	}
	client, err := fxembed.New(viper.GetString("base-url"), viper.GetString("user-agent"), timeout)
	if err != nil {
		return err
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "x-mcp", Version: version}, nil)
	tools.Register(server, client)

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.WithField("base_url", viper.GetString("base-url")).Info("starting x-mcp")
	addr := viper.GetString("http")
	if addr == "" {
		return server.Run(ctx, &mcp.StdioTransport{})
	}
	return serveHTTP(ctx, addr, server)
}

func serveHTTP(ctx context.Context, addr string, server *mcp.Server) error {
	srv := &http.Server{Addr: addr, Handler: newHTTPHandler(server), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	log.WithField("addr", addr).Info("serving streamable HTTP at /")
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newHTTPHandler serves MCP at / and a liveness probe at /healthz.
func newHTTPHandler(server *mcp.Server) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}
