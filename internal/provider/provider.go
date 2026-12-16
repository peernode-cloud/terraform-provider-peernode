// Package provider implements the PeerNode Terraform provider.
package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/peernode-cloud/terraform-provider-peernode/internal/client"
	"github.com/peernode-cloud/terraform-provider-peernode/internal/peernodeconfig"
)

// DefaultEndpoint is the public PeerNode API.
const DefaultEndpoint = "https://peernode.duckdns.org"

var _ provider.Provider = (*peernodeProvider)(nil)

type peernodeProvider struct {
	version string
}

// New returns the provider factory.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &peernodeProvider{version: version} }
}

type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Token    types.String `tfsdk:"token"`
	Profile  types.String `tfsdk:"profile"`
}

func (p *peernodeProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "peernode"
	resp.Version = p.version
}

func (p *peernodeProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage [PeerNode](https://peernode.duckdns.org) resources: Kubernetes clusters and their kubeconfigs, storage buckets (S3-compatible or end-to-end encrypted vaults) and S3 access keys.",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "PeerNode API endpoint. Defaults to `$PEERNODE_ENDPOINT`, then `" + DefaultEndpoint + "`.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "API token (`pnk_...`, created under Settings → API tokens). Defaults to `$PEERNODE_TOKEN`, then the profile's `token`.",
				Optional:            true,
				Sensitive:           true,
			},
			"profile": schema.StringAttribute{
				MarkdownDescription: "Profile in the PeerNode credentials file (`~/.peernode/config`, or `$PEERNODE_CONFIG_FILE`). Defaults to `$PEERNODE_PROFILE`, then `default`.",
				Optional:            true,
			},
		},
	}
}

func (p *peernodeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := os.Getenv("PEERNODE_ENDPOINT")
	if !cfg.Endpoint.IsNull() && !cfg.Endpoint.IsUnknown() {
		endpoint = cfg.Endpoint.ValueString()
	}
	token := os.Getenv("PEERNODE_TOKEN")
	if !cfg.Token.IsNull() && !cfg.Token.IsUnknown() {
		token = cfg.Token.ValueString()
	}
	profile, explicit := "default", false
	if v := os.Getenv("PEERNODE_PROFILE"); v != "" {
		profile, explicit = v, true
	}
	if !cfg.Profile.IsNull() && !cfg.Profile.IsUnknown() {
		profile, explicit = cfg.Profile.ValueString(), true
	}
	if profile == "" {
		profile = "default"
	}
	if endpoint == "" || token == "" {
		path := peernodeconfig.Path()
		profiles, err := peernodeconfig.Load(path)
		if err != nil {
			resp.Diagnostics.AddError("Cannot read PeerNode credentials", fmt.Sprintf("%s: %s", path, err))
			return
		}
		p, ok := profiles[profile]
		switch {
		case ok:
			if endpoint == "" {
				endpoint = p.Server
			}
			if token == "" {
				token = p.Token
			}
		case explicit:
			resp.Diagnostics.AddError("Unknown PeerNode profile",
				fmt.Sprintf("Profile %q is not in %s. Run `peernode login --profile %s --token ...` or set `token`/PEERNODE_TOKEN.", profile, path, profile))
			return
		}
	}
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	if token == "" {
		resp.Diagnostics.AddError("Missing PeerNode API token",
			"Set the provider's `token` argument, the PEERNODE_TOKEN environment variable, or save a profile with `peernode login` ("+peernodeconfig.Path()+"; Settings → API tokens).")
		return
	}
	c := client.New(endpoint, token, "terraform-provider-peernode/"+p.version)
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *peernodeProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewClusterResource, NewKubeconfigResource, NewBucketResource, NewAccessKeyResource}
}

func (p *peernodeProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{NewClusterDataSource}
}
