package prawnwire_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/prawnwire/prawnwire-go"
)

type genericOperation struct {
	style string
	path  []string
	call  func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error)
}

// verbatim keys hold user data or free form documents: their own keys are never renamed.
var verbatim = map[string]bool{
	"fields": true, "metadata": true, "properties": true, "templateModel": true, "testRenderModel": true,
	"suggestedTemplateModel": true, "blocks": true, "trigger": true, "config": true, "scope": true, "criteria": true,
	"rule": true, "style": true, "listBlocks": true, "allBlocks": true, "goal": true, "lanes": true, "steps": true,
	"lists": true, "event": true, "email": true,
}

// wireKey writes a neutral camelCase name the way the route writes it.
func wireKey(key, style string) string {
	if style == "email" {
		out := strings.ToUpper(key[:1]) + key[1:]
		if strings.HasSuffix(out, "Id") && out != "TemplateId" && out != "AssociatedServerId" {
			out = strings.TrimSuffix(out, "Id") + "ID"
		}
		return out
	}
	var b strings.Builder
	for _, r := range key {
		if unicode.IsUpper(r) {
			b.WriteByte('_')
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func wireKeys(v any, style string) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, child := range v {
			if verbatim[k] {
				out[wireKey(k, style)] = child
				continue
			}
			out[wireKey(k, style)] = wireKeys(child, style)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = wireKeys(child, style)
		}
		return out
	}
	return v
}

// items are the elements of a batch operation's array, as maps.
func items(p map[string]any, key string) []map[string]any {
	list, _ := p[key].([]any)
	out := make([]map[string]any, len(list))
	for i, item := range list {
		out[i], _ = item.(map[string]any)
	}
	return out
}

func invokeGeneric(t *testing.T, ctx context.Context, c *prawnwire.Client, g genericOperation, raw json.RawMessage) (any, error) {
	t.Helper()
	var in map[string]any
	if err := json.Unmarshal(raw, &in); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(g.path))
	for i, name := range g.path {
		ids[i], _ = in[name].(string)
		delete(in, name)
	}
	var p map[string]any
	if len(in) > 0 {
		p = wireKeys(in, g.style).(map[string]any)
	}
	return g.call(ctx, c, ids, p)
}

// genericOperations are the operations the SDK implements from the contract rules (conformance README 2.1). path names the
// path parameters of the neutral input, in order.
var genericOperations = map[string]genericOperation{
	"templates.list": {style: "email", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.List(ctx, p)
	}},
	"templates.create": {style: "email", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.Create(ctx, p)
	}},
	"templates.validate": {style: "email", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.Validate(ctx, p)
	}},
	"templates.stats": {style: "email", path: []string{"templateIdOrAlias"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.Stats(ctx, ids[0])
	}},
	"templates.get": {style: "email", path: []string{"templateIdOrAlias"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.Get(ctx, ids[0])
	}},
	"templates.edit": {style: "email", path: []string{"templateIdOrAlias"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.Edit(ctx, ids[0], p)
	}},
	"templates.delete": {style: "email", path: []string{"templateIdOrAlias"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Templates.Delete(ctx, ids[0])
	}},
	"suppressions.settings": {style: "email", path: []string{"stream"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Suppressions.Settings(ctx, ids[0])
	}},
	"suppressions.updateSettings": {style: "email", path: []string{"stream"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Suppressions.UpdateSettings(ctx, ids[0], p)
	}},
	"contacts.batch": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Contacts.Batch(ctx, items(p, "contacts"))
	}},
	"contacts.delete": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Contacts.Delete(ctx, p)
	}},
	"contacts.suppression": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Contacts.Suppression(ctx, p)
	}},
	"contacts.suppressionRemove": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Contacts.SuppressionRemove(ctx, p)
	}},
	"events.send": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Events.Send(ctx, p)
	}},
	"events.batch": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Events.Batch(ctx, items(p, "events"))
	}},
	"events.names": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Events.Names(ctx)
	}},
	"events.declare": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Events.Declare(ctx, p)
	}},
	"lists.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Lists.Create(ctx, p)
	}},
	"fields.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Fields.Create(ctx, p)
	}},
	"fields.delete": {style: "snake", path: []string{"key"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Fields.Delete(ctx, ids[0])
	}},
	"sendingAddresses.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.SendingAddresses.List(ctx)
	}},
	"campaigns.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.List(ctx, p)
	}},
	"campaigns.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Create(ctx, p)
	}},
	"campaigns.get": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Get(ctx, ids[0])
	}},
	"campaigns.update": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Update(ctx, ids[0], p)
	}},
	"campaigns.duplicate": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Duplicate(ctx, ids[0])
	}},
	"campaigns.submit": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Submit(ctx, ids[0], p)
	}},
	"campaigns.schedule": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Schedule(ctx, ids[0], p)
	}},
	"campaigns.pause": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Pause(ctx, ids[0])
	}},
	"campaigns.resume": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Resume(ctx, ids[0])
	}},
	"campaigns.cancel": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Cancel(ctx, ids[0])
	}},
	"campaigns.report": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.Report(ctx, ids[0])
	}},
	"flows.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.List(ctx, p)
	}},
	"flows.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Create(ctx, p)
	}},
	"flows.get": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Get(ctx, ids[0])
	}},
	"flows.update": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Update(ctx, ids[0], p)
	}},
	"flows.duplicate": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Duplicate(ctx, ids[0])
	}},
	"flows.turnOn": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.TurnOn(ctx, ids[0])
	}},
	"flows.turnOff": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.TurnOff(ctx, ids[0])
	}},
	"flows.pause": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Pause(ctx, ids[0])
	}},
	"flows.resume": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Resume(ctx, ids[0])
	}},
	"flows.stop": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Stop(ctx, ids[0])
	}},
	"flows.backfill": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Backfill(ctx, ids[0], p)
	}},
	"flows.report": {style: "snake", path: []string{"flowId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Flows.Report(ctx, ids[0])
	}},
	"lists.get": {style: "snake", path: []string{"listId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Lists.Get(ctx, ids[0])
	}},
	"lists.update": {style: "snake", path: []string{"listId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Lists.Update(ctx, ids[0], p)
	}},
	"lists.delete": {style: "snake", path: []string{"listId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Lists.Delete(ctx, ids[0])
	}},
	"segments.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Segments.List(ctx, p)
	}},
	"segments.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Segments.Create(ctx, p)
	}},
	"segments.count": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Segments.Count(ctx, p)
	}},
	"segments.update": {style: "snake", path: []string{"segmentId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Segments.Update(ctx, ids[0], p)
	}},
	"segments.delete": {style: "snake", path: []string{"segmentId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Segments.Delete(ctx, ids[0])
	}},
	"forms.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Forms.List(ctx)
	}},
	"forms.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Forms.Create(ctx, p)
	}},
	"forms.update": {style: "snake", path: []string{"formId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Forms.Update(ctx, ids[0], p)
	}},
	"forms.delete": {style: "snake", path: []string{"formId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Forms.Delete(ctx, ids[0])
	}},
	"goals.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Goals.List(ctx)
	}},
	"goals.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Goals.Create(ctx, p)
	}},
	"goals.update": {style: "snake", path: []string{"goalId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Goals.Update(ctx, ids[0], p)
	}},
	"goals.delete": {style: "snake", path: []string{"goalId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Goals.Delete(ctx, ids[0])
	}},
	"folders.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Folders.List(ctx, p)
	}},
	"folders.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Folders.Create(ctx, p)
	}},
	"folders.rename": {style: "snake", path: []string{"folderId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Folders.Rename(ctx, ids[0], p)
	}},
	"folders.delete": {style: "snake", path: []string{"folderId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Folders.Delete(ctx, ids[0])
	}},
	"folders.move": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Folders.Move(ctx, p)
	}},
	"campaigns.attachGoal": {style: "snake", path: []string{"campaignId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Campaigns.AttachGoal(ctx, ids[0], p)
	}},
	"newsletters.render": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Newsletters.Render(ctx, p)
	}},
	"newsletters.check": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Newsletters.Check(ctx, p)
	}},
	"newsletters.test": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Newsletters.Test(ctx, p)
	}},
	"themes.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Themes.List(ctx)
	}},
	"themes.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Themes.Create(ctx, p)
	}},
	"themes.update": {style: "snake", path: []string{"themeId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Themes.Update(ctx, ids[0], p)
	}},
	"themes.delete": {style: "snake", path: []string{"themeId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Themes.Delete(ctx, ids[0])
	}},
	"themes.setDefault": {style: "snake", path: []string{"themeId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Themes.SetDefault(ctx, ids[0])
	}},
	"components.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Components.List(ctx, p)
	}},
	"components.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Components.Create(ctx, p)
	}},
	"components.get": {style: "snake", path: []string{"componentId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Components.Get(ctx, ids[0])
	}},
	"components.update": {style: "snake", path: []string{"componentId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Components.Update(ctx, ids[0], p)
	}},
	"components.delete": {style: "snake", path: []string{"componentId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Components.Delete(ctx, ids[0])
	}},
	"footers.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Footers.List(ctx)
	}},
	"footers.create": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Footers.Create(ctx, p)
	}},
	"footers.update": {style: "snake", path: []string{"footerId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Footers.Update(ctx, ids[0], p)
	}},
	"footers.delete": {style: "snake", path: []string{"footerId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Footers.Delete(ctx, ids[0])
	}},
	"footers.setDefault": {style: "snake", path: []string{"footerId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Footers.SetDefault(ctx, ids[0])
	}},
	"lists.setFooter": {style: "snake", path: []string{"listId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Lists.SetFooter(ctx, ids[0], p)
	}},
	"assets.list": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Assets.List(ctx, p)
	}},
	"assets.upload": {style: "snake", path: []string{}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Assets.Upload(ctx, p)
	}},
	"assets.update": {style: "snake", path: []string{"assetId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Assets.Update(ctx, ids[0], p)
	}},
	"assets.delete": {style: "snake", path: []string{"assetId"}, call: func(ctx context.Context, c *prawnwire.Client, ids []string, p map[string]any) (any, error) {
		return c.Assets.Delete(ctx, ids[0])
	}},
}
