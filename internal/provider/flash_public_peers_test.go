package provider

import (
	"context"
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestPublicPeerRoundTrip(t *testing.T) {
	ctx := context.Background()
	id := "00000000-0000-0000-0000-000000000123"
	ids := types.SetValueMust(types.StringType, []attr.Value{types.StringValue(id)})
	model := flashServiceModel{PublicIngressMode: types.StringValue("same_organization"), PublicEgressMode: types.StringValue("selected"), PublicEgressServiceIDs: ids}
	var d diag.Diagnostics
	spec := flashSpecFromModel(ctx, model, &d)
	if d.HasError() {
		t.Fatal(d)
	}
	body, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil {
		t.Fatal(err)
	}
	var peers flashPublicPeers
	if err := json.Unmarshal(obj["public_peers"], &peers); err != nil {
		t.Fatal(err)
	}
	if peers.Ingress.Mode != "same_organization" || peers.Egress.Mode != "selected" || len(peers.Egress.ServiceIDs) != 1 || peers.Egress.ServiceIDs[0] != id {
		t.Fatalf("unexpected policy %s", body)
	}
	var state flashServiceModel
	setPublicPeers(ctx, &state, &peers, &d)
	if d.HasError() || !state.PublicEgressServiceIDs.Equal(ids) || !state.PublicIngressMode.Equal(model.PublicIngressMode) {
		t.Fatalf("peer state mismatch %v", d)
	}
	setPublicPeers(ctx, &state, nil, &d)
	if state.PublicIngressMode.ValueString() != "disabled" || state.PublicEgressMode.ValueString() != "disabled" || len(state.PublicEgressServiceIDs.Elements()) != 0 {
		t.Fatal("legacy spec kept stale grants")
	}
}

func TestInvalidPublicPeers(t *testing.T) {
	for _, model := range []flashServiceModel{
		{PublicIngressMode: types.StringValue("selected")},
		{PublicIngressMode: types.StringValue("all"), EndpointMode: types.StringValue("web")},
		{PublicEgressMode: types.StringValue("all"), EgressMode: types.StringValue("disabled")},
		{PublicEgressMode: types.StringValue("selected"), PublicEgressServiceIDs: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("invalid")})},
		{PublicIngressMode: types.StringValue("same_organization"), PublicIngressServiceIDs: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("00000000-0000-0000-0000-000000000001")})},
	} {
		var d diag.Diagnostics
		validateFlashContract(model, &d)
		if !d.HasError() {
			t.Fatalf("invalid policy passed %v", model)
		}
	}
	var d diag.Diagnostics
	validatePublicPeers(flashServiceModel{PublicEgressMode: types.StringValue("selected"), PublicEgressServiceIDs: types.SetUnknown(types.StringType)}, &d)
	if d.HasError() {
		t.Fatal(d)
	}
}
