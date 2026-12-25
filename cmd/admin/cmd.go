// Package admin implements the "abc admin" command group.
//
// admin groups service health checks and app-level entity management
// (users, workspaces, organizations) under a single administrative surface.
// All write operations require --sudo.
package admin

import (
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/boundary"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/consul"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/eget"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/env"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/grafana"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/hashiup"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/loki"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/minio"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/nebula"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/nomad"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/nomadpack"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/ntfy"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/postgres"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/probe"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/prometheus"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/rclone"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/rustfs"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/serviceconfig"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/tailscale"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/pulumi"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/terraform"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/tools"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/traefik"
	"github.com/abc-cluster/abc-cluster-cli/cmd/admin/vault"
	adminworkbench "github.com/abc-cluster/abc-cluster-cli/cmd/admin/workbench"
	"github.com/abc-cluster/abc-cluster-cli/cmd/service"
	"github.com/spf13/cobra"
)

// NewCmd returns the "admin" subcommand group.
func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "admin",
		Short: "Administrative commands: services and app-level entity management",
		Long: `Commands for cluster administrators.

  abc admin health                                    Aggregate health check across all floor services
  abc admin services ping nomad                       Check connectivity to a backend service
  abc admin services nomad cli -- job status -short   Run the preconfigured Nomad CLI
	abc admin services nomad-pack cli -- plan ./packs/hello-world   Run the local nomad-pack CLI
  abc admin services minio cli ls local               Run the local MinIO client CLI
	abc admin services postgres cli -- -h 127.0.0.1 -U postgres     Run the local PostgreSQL client CLI
	abc admin services grafana cli -- plugins ls        Run the local Grafana CLI
	abc admin services hashi-up cli -- --help           Run the local hashi-up CLI
	abc admin services terraform cli -- plan             Run the local Terraform CLI
	abc admin services pulumi cli -- up --yes            Run the local Pulumi CLI (per-service form)
	abc admin services cli pulumi -- up --yes            Run any service CLI (unified form)
	abc admin services boundary cli -- --version         Run the local Boundary CLI
	abc admin services consul cli -- members             Run the local Consul CLI
	abc admin services eget cli -- --help                Run the local eget CLI
  abc admin services vault cli status                 Run the local Vault or OpenBao (bao) CLI
  abc admin services loki query '{task="minio"}'      Query Loki logs directly
  abc admin services loki cli -- query '{job="nomad"}'  Run logcli passthrough
  abc admin services prometheus query 'nomad_client_allocated_cpu'  Instant PromQL query
  abc admin services ntfy send abc-jobs "Maintenance at 22:00"      Send push notification
	abc admin services ntfy cli -- pub abc-jobs "hello"  Run the local ntfy CLI
  abc admin services ntfy list abc-jobs               List recent ntfy messages
  abc admin services traefik cli version              Run the local Traefik CLI
  abc admin services config sync                      Sync ~/.abc admin.services.* from Nomad (abc-nodes)`,
	}

	// services sub-group — reuses the existing service package.
	svcCmd := service.NewCmd()
	svcCmd.Use = "services"
	svcCmd.Short = "Inspect backend service health and versions"

	// Add service sub-commands.
	svcCmd.AddCommand(nomad.NewCmd())
	svcCmd.AddCommand(nomadpack.NewCmd())
	svcCmd.AddCommand(probe.NewCmd())
	svcCmd.AddCommand(tailscale.NewCmd())
	svcCmd.AddCommand(minio.NewCmd())
	svcCmd.AddCommand(postgres.NewCmd())
	svcCmd.AddCommand(hashiup.NewCmd())
	svcCmd.AddCommand(terraform.NewCmd())
	svcCmd.AddCommand(pulumi.NewCmd())
	svcCmd.AddCommand(boundary.NewCmd())
	svcCmd.AddCommand(consul.NewCmd())
	svcCmd.AddCommand(eget.NewCmd())
	svcCmd.AddCommand(nebula.NewCmd())
	svcCmd.AddCommand(rustfs.NewCmd())
	svcCmd.AddCommand(vault.NewCmd())
	svcCmd.AddCommand(rclone.NewCmd())
	svcCmd.AddCommand(traefik.NewCmd())
	svcCmd.AddCommand(serviceconfig.NewCmd())
	svcCmd.AddCommand(adminworkbench.NewCmd())
	// Floor observability & notifications.
	svcCmd.AddCommand(loki.NewCmd())
	svcCmd.AddCommand(prometheus.NewCmd())
	svcCmd.AddCommand(grafana.NewCmd())
	svcCmd.AddCommand(ntfy.NewCmd())
	cmd.AddCommand(svcCmd)

	// Aggregate health check.
	cmd.AddCommand(newHealthCmd())

	// tools sub-group — operator-side binary cache + cluster S3 push.
	cmd.AddCommand(tools.NewCmd())

	// env sub-group — env-var resolution introspection (operator diagnostics).
	cmd.AddCommand(env.NewCmd())

	// app sub-group — application-level entity management.
	cmd.AddCommand(newAppCmd())

	return cmd
}

// newAppCmd returns the "app" subcommand group for application-level entities.
func newAppCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "Manage application-level entities: workspaces, organizations",
		Long: `Commands for managing application-level entities on the ABC-cluster platform.

(Nomad namespaces are managed with: abc admin services nomad cli -- namespace <args>)`,
	}

	return cmd
}
