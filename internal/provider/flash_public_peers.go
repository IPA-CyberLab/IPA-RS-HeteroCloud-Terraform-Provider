package provider

import (
	"context"
	"regexp"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type flashPeerRule struct {
	Mode       string   `json:"mode"`
	ServiceIDs []string `json:"service_ids,omitempty"`
}
type flashPublicPeers struct {
	Ingress flashPeerRule `json:"ingress"`
	Egress  flashPeerRule `json:"egress"`
}

var peerServiceID = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func peerMode(value string) string {
	if value == "" {
		return "disabled"
	}
	return value
}

func validatePublicPeers(m flashServiceModel, d *diag.Diagnostics) {
	for _, rule := range []struct {
		direction string
		mode      types.String
		ids       types.Set
	}{
		{"ingress", m.PublicIngressMode, m.PublicIngressServiceIDs},
		{"egress", m.PublicEgressMode, m.PublicEgressServiceIDs},
	} {
		if rule.mode.IsUnknown() {
			continue
		}
		mode := peerMode(rule.mode.ValueString())
		prefix := "public_" + rule.direction
		if mode != "disabled" {
			if rule.direction == "ingress" && (m.ExposureType.ValueString() == "internal" || m.EndpointMode.ValueString() == "web" || (!m.Ports.IsUnknown() && !m.Ports.IsNull() && len(m.Ports.Elements()) == 0)) {
				d.AddAttributeError(path.Root(prefix+"_mode"), "Invalid Flash public ingress", "Publish TCP or UDP ports with an ip or load_balancer endpoint.")
			}
			if rule.direction == "egress" && m.EgressMode.ValueString() == "disabled" {
				d.AddAttributeError(path.Root(prefix+"_mode"), "Invalid Flash public egress", "Enable outbound traffic first.")
			}
		}
		if rule.ids.IsUnknown() {
			continue
		}
		ids := rule.ids.Elements()
		key := path.Root(prefix + "_service_ids")
		if (mode == "selected") != (len(ids) > 0) || len(ids) > 64 {
			d.AddAttributeError(key, "Invalid Flash public peers", "Supply 1 to 64 service UUIDs only when the mode is selected.")
		}
		for _, item := range ids {
			if item.IsUnknown() {
				continue
			}
			id, ok := item.(types.String)
			if !ok || !peerServiceID.MatchString(id.ValueString()) || id.ValueString() == "00000000-0000-0000-0000-000000000000" {
				d.AddAttributeError(key, "Invalid Flash peer ID", "Use canonical lowercase non-nil service UUIDs.")
			}
		}
	}
}

func publicPeersFromModel(ctx context.Context, m flashServiceModel, d *diag.Diagnostics) *flashPublicPeers {
	rule := func(mode types.String, ids types.Set) flashPeerRule {
		list := stringSliceFromSet(ctx, ids, d)
		sort.Strings(list)
		return flashPeerRule{Mode: peerMode(mode.ValueString()), ServiceIDs: list}
	}
	return &flashPublicPeers{Ingress: rule(m.PublicIngressMode, m.PublicIngressServiceIDs), Egress: rule(m.PublicEgressMode, m.PublicEgressServiceIDs)}
}

func setPublicPeers(ctx context.Context, m *flashServiceModel, peers *flashPublicPeers, d *diag.Diagnostics) {
	if peers == nil {
		peers = &flashPublicPeers{}
	}
	m.PublicIngressMode = types.StringValue(peerMode(peers.Ingress.Mode))
	m.PublicEgressMode = types.StringValue(peerMode(peers.Egress.Mode))
	m.PublicIngressServiceIDs = setFromStrings(ctx, m.PublicIngressServiceIDs, peers.Ingress.ServiceIDs, d)
	m.PublicEgressServiceIDs = setFromStrings(ctx, m.PublicEgressServiceIDs, peers.Egress.ServiceIDs, d)
}
