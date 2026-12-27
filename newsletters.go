package prawnwire

import (
	"context"
	"net/http"
)

// The services below take and return JSON objects as maps, under the API's own names: snake_case for the Newsletters
// routes (user_id, created_at) and PascalCase for the template routes (TemplateAlias, MessageID). A lone "data" of an answer is
// unwrapped. The values under "fields", "metadata", "properties", "TemplateModel" and the documents you write
// ("blocks", "steps", "criteria") are yours and are never touched.

// TemplatesService manages your own templates, for sending with [EmailsService.SendWithTemplate]. It needs the templates scope. Use [Client.Templates].
type TemplatesService struct{ t *transport }

// EventsService records events about your contacts, which start flows and show in their history. Use [Client.Events].
type EventsService struct{ t *transport }

// SegmentsService manages the saved segments of a list. Use [Client.Segments].
type SegmentsService struct{ t *transport }

// FormsService manages signup forms. Use [Client.Forms].
type FormsService struct{ t *transport }

// GoalsService manages the goals a campaign is measured against. Use [Client.Goals].
type GoalsService struct{ t *transport }

// FoldersService manages the folders for campaigns, flows and components. Use [Client.Folders].
type FoldersService struct{ t *transport }

// CampaignsService manages newsletter campaigns. Use [Client.Campaigns].
type CampaignsService struct{ t *transport }

// FlowsService manages automated flows. Use [Client.Flows].
type FlowsService struct{ t *transport }

// NewslettersService renders, checks and tests an email before it goes out. Use [Client.Newsletters].
type NewslettersService struct{ t *transport }

// ThemesService manages email themes. Use [Client.Themes].
type ThemesService struct{ t *transport }

// ComponentsService manages reusable blocks for emails. Use [Client.Components].
type ComponentsService struct{ t *transport }

// FootersService manages email footers. Use [Client.Footers].
type FootersService struct{ t *transport }

// AssetsService manages images for emails. Use [Client.Assets].
type AssetsService struct{ t *transport }

// SendingAddressesService lists the addresses a list can send from. Use [Client.SendingAddresses].
type SendingAddressesService struct{ t *transport }

// List list templates.
func (s *TemplatesService) List(ctx context.Context, query map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/templates", query: queryOf(query)})
}

// Create create a template.
func (s *TemplatesService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/templates", body: requiredBody(params)})
}

// Validate validate template content.
func (s *TemplatesService) Validate(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/templates/validate", body: requiredBody(params)})
}

// Stats counts for a template.
func (s *TemplatesService) Stats(ctx context.Context, templateIDOrAlias string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/templates/" + escape(templateIDOrAlias) + "/stats"})
}

// Get get a template.
func (s *TemplatesService) Get(ctx context.Context, templateIDOrAlias string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/templates/" + escape(templateIDOrAlias)})
}

// Edit edit a template.
func (s *TemplatesService) Edit(ctx context.Context, templateIDOrAlias string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPut, path: "/templates/" + escape(templateIDOrAlias), body: requiredBody(params)})
}

// Delete delete a template.
func (s *TemplatesService) Delete(ctx context.Context, templateIDOrAlias string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/templates/" + escape(templateIDOrAlias)})
}

// Settings how long hard bounces stay suppressed.
func (s *SuppressionsService) Settings(ctx context.Context, stream string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/message-streams/" + escape(stream) + "/suppressions/settings"})
}

// UpdateSettings lift hard bounces after a number of days, or keep them.
func (s *SuppressionsService) UpdateSettings(ctx context.Context, stream string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPut, path: "/message-streams/" + escape(stream) + "/suppressions/settings", body: requiredBody(params)})
}

// Batch create or update up to 1,000 contacts.
func (s *ContactsService) Batch(ctx context.Context, contacts []map[string]any) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/contacts/batch", body: wire{"contacts": contacts}})
}

// Delete delete a contact.
func (s *ContactsService) Delete(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/contacts/delete", body: requiredBody(params)})
}

// Suppression whether a contact is kept from newsletter mail, and why.
func (s *ContactsService) Suppression(ctx context.Context, query map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/contacts/suppression", query: queryOf(query)})
}

// SuppressionRemove subscribe a bounced contact again.
func (s *ContactsService) SuppressionRemove(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/contacts/suppression/remove", body: requiredBody(params)})
}

// Send send an event about a contact.
func (s *EventsService) Send(ctx context.Context, params map[string]any) (map[string]any, error) {
	body, headers := idempotencyHeader(params)
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/events", body: body, headers: headers})
}

// Batch record up to 1,000 events.
func (s *EventsService) Batch(ctx context.Context, events []map[string]any) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/events/batch", body: wire{"events": events}})
}

// Names list event names.
func (s *EventsService) Names(ctx context.Context) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/events/names"})
}

// Declare declare an event name and its property types.
func (s *EventsService) Declare(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/events/names", body: requiredBody(params)})
}

// Create create a list.
func (s *ListsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/lists", body: requiredBody(params)})
}

// Create create a contact field.
func (s *FieldsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/fields", body: requiredBody(params)})
}

// Delete delete a contact field.
func (s *FieldsService) Delete(ctx context.Context, key string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/fields/" + escape(key)})
}

// List the addresses Prawnwire sends from.
func (s *SendingAddressesService) List(ctx context.Context) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/sending-addresses"})
}

// List list campaigns, newest first.
func (s *CampaignsService) List(ctx context.Context, query map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/campaigns", query: queryOf(query)})
}

// Create create a draft.
func (s *CampaignsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns", body: requiredBody(params)})
}

// Get a campaign with its body.
func (s *CampaignsService) Get(ctx context.Context, campaignID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/campaigns/" + escape(campaignID)})
}

// Update edit a draft, naming the revision it edits.
func (s *CampaignsService) Update(ctx context.Context, campaignID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/campaigns/" + escape(campaignID), body: requiredBody(params)})
}

// Duplicate copy a campaign into a new draft.
func (s *CampaignsService) Duplicate(ctx context.Context, campaignID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/duplicate"})
}

// Submit send a draft to its checks.
func (s *CampaignsService) Submit(ctx context.Context, campaignID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/submit", body: optionalBody(params)})
}

// Schedule send a draft to its checks, to start at a set time.
func (s *CampaignsService) Schedule(ctx context.Context, campaignID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/schedule", body: requiredBody(params)})
}

// Pause pause a scheduled or sending campaign.
func (s *CampaignsService) Pause(ctx context.Context, campaignID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/pause"})
}

// Resume continue a campaign you paused.
func (s *CampaignsService) Resume(ctx context.Context, campaignID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/resume"})
}

// Cancel stop a campaign for good.
func (s *CampaignsService) Cancel(ctx context.Context, campaignID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/cancel"})
}

// Report where a campaign stands and how it did.
func (s *CampaignsService) Report(ctx context.Context, campaignID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/campaigns/" + escape(campaignID) + "/report"})
}

// List list flows.
func (s *FlowsService) List(ctx context.Context, query map[string]any) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/flows", query: queryOf(query)})
}

// Create create a flow, off.
func (s *FlowsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows", body: requiredBody(params)})
}

// Get a flow with its steps and each email's sends.
func (s *FlowsService) Get(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/flows/" + escape(flowID)})
}

// Update edit a flow, naming the revision it edits.
func (s *FlowsService) Update(ctx context.Context, flowID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/flows/" + escape(flowID), body: requiredBody(params)})
}

// Duplicate copy a flow, off.
func (s *FlowsService) Duplicate(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/duplicate"})
}

// TurnOn turn a flow on.
func (s *FlowsService) TurnOn(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/turn-on"})
}

// TurnOff turn a flow off.
func (s *FlowsService) TurnOff(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/turn-off"})
}

// Pause pause a flow, keeping every run where it is.
func (s *FlowsService) Pause(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/pause"})
}

// Resume resume a paused flow.
func (s *FlowsService) Resume(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/resume"})
}

// Stop end every run of a flow.
func (s *FlowsService) Stop(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/stop"})
}

// Backfill add contacts who already match.
func (s *FlowsService) Backfill(ctx context.Context, flowID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/flows/" + escape(flowID) + "/backfill", body: requiredBody(params)})
}

// Report runs, each step's results and each split test's lanes.
func (s *FlowsService) Report(ctx context.Context, flowID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/flows/" + escape(flowID) + "/report"})
}

// Get a list with its settings.
func (s *ListsService) Get(ctx context.Context, listID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/lists/" + escape(listID)})
}

// Update change a list.
func (s *ListsService) Update(ctx context.Context, listID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/lists/" + escape(listID), body: requiredBody(params)})
}

// Delete delete a list; its contacts stay.
func (s *ListsService) Delete(ctx context.Context, listID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/lists/" + escape(listID)})
}

// List a list's segments.
func (s *SegmentsService) List(ctx context.Context, query map[string]any) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/segments", query: queryOf(query)})
}

// Create save a segment.
func (s *SegmentsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/segments", body: requiredBody(params)})
}

// Count count who criteria match, before saving.
func (s *SegmentsService) Count(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/segments/count", body: requiredBody(params)})
}

// Update change a segment.
func (s *SegmentsService) Update(ctx context.Context, segmentID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/segments/" + escape(segmentID), body: requiredBody(params)})
}

// Delete delete a segment no campaign, flow or goal uses.
func (s *SegmentsService) Delete(ctx context.Context, segmentID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/segments/" + escape(segmentID)})
}

// List signup forms, each with its address.
func (s *FormsService) List(ctx context.Context) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/forms"})
}

// Create create a signup form.
func (s *FormsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/forms", body: requiredBody(params)})
}

// Update change a signup form.
func (s *FormsService) Update(ctx context.Context, formID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/forms/" + escape(formID), body: requiredBody(params)})
}

// Delete delete a signup form.
func (s *FormsService) Delete(ctx context.Context, formID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/forms/" + escape(formID)})
}

// List goals.
func (s *GoalsService) List(ctx context.Context) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/goals"})
}

// Create create a goal.
func (s *GoalsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/goals", body: requiredBody(params)})
}

// Update change a goal.
func (s *GoalsService) Update(ctx context.Context, goalID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/goals/" + escape(goalID), body: requiredBody(params)})
}

// Delete delete a goal.
func (s *GoalsService) Delete(ctx context.Context, goalID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/goals/" + escape(goalID)})
}

// List folders of a kind.
func (s *FoldersService) List(ctx context.Context, query map[string]any) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/folders", query: queryOf(query)})
}

// Create create a folder.
func (s *FoldersService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/folders", body: requiredBody(params)})
}

// Rename rename a folder.
func (s *FoldersService) Rename(ctx context.Context, folderID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/folders/" + escape(folderID), body: requiredBody(params)})
}

// Delete delete a folder; its items stay.
func (s *FoldersService) Delete(ctx context.Context, folderID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/folders/" + escape(folderID)})
}

// Move move an item into a folder, or out.
func (s *FoldersService) Move(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/folders/move", body: requiredBody(params)})
}

// AttachGoal attach a goal to a campaign before it sends, or detach it.
func (s *CampaignsService) AttachGoal(ctx context.Context, campaignID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/campaigns/" + escape(campaignID) + "/goal", body: requiredBody(params)})
}

// Render render an email as one reader gets it.
func (s *NewslettersService) Render(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/newsletters/render", body: requiredBody(params)})
}

// Check run the pre-send checks.
func (s *NewslettersService) Check(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/newsletters/check", body: requiredBody(params)})
}

// Test send a test copy of a campaign to the team.
func (s *NewslettersService) Test(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/newsletters/test", body: requiredBody(params)})
}

// List list themes.
func (s *ThemesService) List(ctx context.Context) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/themes"})
}

// Create create a theme.
func (s *ThemesService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/themes", body: requiredBody(params)})
}

// Update change a theme and restyle the emails built with it.
func (s *ThemesService) Update(ctx context.Context, themeID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/themes/" + escape(themeID), body: requiredBody(params)})
}

// Delete delete a theme.
func (s *ThemesService) Delete(ctx context.Context, themeID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/themes/" + escape(themeID)})
}

// SetDefault make a theme the one new emails start with.
func (s *ThemesService) SetDefault(ctx context.Context, themeID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/themes/" + escape(themeID) + "/default"})
}

// List list components.
func (s *ComponentsService) List(ctx context.Context, query map[string]any) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/components", query: queryOf(query)})
}

// Create create a component.
func (s *ComponentsService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/components", body: requiredBody(params)})
}

// Get a component and where it is used.
func (s *ComponentsService) Get(ctx context.Context, componentID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/components/" + escape(componentID)})
}

// Update change a component and its unedited copies.
func (s *ComponentsService) Update(ctx context.Context, componentID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/components/" + escape(componentID), body: requiredBody(params)})
}

// Delete delete a component.
func (s *ComponentsService) Delete(ctx context.Context, componentID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/components/" + escape(componentID)})
}

// List list footers.
func (s *FootersService) List(ctx context.Context) ([]map[string]any, error) {
	return callGeneric[[]map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/footers"})
}

// Create create a footer.
func (s *FootersService) Create(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/footers", body: requiredBody(params)})
}

// Update change a footer and the emails that use it.
func (s *FootersService) Update(ctx context.Context, footerID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/footers/" + escape(footerID), body: requiredBody(params)})
}

// Delete delete a footer.
func (s *FootersService) Delete(ctx context.Context, footerID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/footers/" + escape(footerID)})
}

// SetDefault make a footer the organization's default.
func (s *FootersService) SetDefault(ctx context.Context, footerID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/footers/" + escape(footerID) + "/default"})
}

// SetFooter give a list its own footer, or null for the default.
func (s *ListsService) SetFooter(ctx context.Context, listID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPut, path: "/lists/" + escape(listID) + "/footer", body: requiredBody(params)})
}

// List page the image library, newest first.
func (s *AssetsService) List(ctx context.Context, query map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodGet, path: "/assets", query: queryOf(query)})
}

// Upload upload an image, prepared for email.
func (s *AssetsService) Upload(ctx context.Context, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPost, path: "/assets", body: requiredBody(params)})
}

// Update change an image's name or alt text.
func (s *AssetsService) Update(ctx context.Context, assetID string, params map[string]any) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodPatch, path: "/assets/" + escape(assetID), body: requiredBody(params)})
}

// Delete remove an image from the library.
func (s *AssetsService) Delete(ctx context.Context, assetID string) (map[string]any, error) {
	return callGeneric[map[string]any](ctx, s.t, request{method: http.MethodDelete, path: "/assets/" + escape(assetID)})
}
