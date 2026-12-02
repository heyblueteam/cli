package automations

import (
	"encoding/json"
	"strings"
	"testing"
)

func parseExisting(t *testing.T, s string) *existingAction {
	t.Helper()
	var ex existingAction
	if err := json.Unmarshal([]byte(s), &ex); err != nil {
		t.Fatal(err)
	}
	return &ex
}

const emailJSON = `{"type":"SEND_EMAIL","metadata":{"email":{"from":"a@x.com","to":["old@x.com"],"cc":["cc@x.com"],"subject":"Hi","content":"<p>Body</p>"}}}`

func TestMergeActionKeepsEmailFields(t *testing.T) {
	a, err := mergeAction(1, actionFlags{EmailTo: "new@x.com", DueIn: -1}, parseExisting(t, emailJSON))
	if err != nil {
		t.Fatal(err)
	}
	e := a.Metadata.Email
	if a.Type != "SEND_EMAIL" || e.Subject != "Hi" || e.Content != "<p>Body</p>" || e.From != "a@x.com" || e.To[0] != "new@x.com" || e.Cc[0] != "cc@x.com" {
		t.Fatalf("unexpected merge: %+v %+v", a, e)
	}
}

func TestMergeActionSubjectOnlyKeepsRecipients(t *testing.T) {
	a, err := mergeAction(1, actionFlags{EmailSubject: "New", DueIn: -1}, parseExisting(t, emailJSON))
	if err != nil || a.Metadata.Email.Subject != "New" || a.Metadata.Email.To[0] != "old@x.com" {
		t.Fatalf("got %+v err %v", a, err)
	}
}

func TestMergeActionColorOnlyFillsType(t *testing.T) {
	a, err := mergeAction(1, actionFlags{Color: "#f00", DueIn: -1}, parseExisting(t, `{"type":"ADD_COLOR"}`))
	if err != nil || a.Type != "ADD_COLOR" || *a.Color != "#f00" {
		t.Fatalf("got %+v err %v", a, err)
	}
}

func TestMergeActionNoExistingNeedsType(t *testing.T) {
	if _, err := mergeAction(2, actionFlags{Color: "#f00", DueIn: -1}, nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestMergeActionEmailWithoutRecipientFails(t *testing.T) {
	if _, err := mergeAction(1, actionFlags{Type: "SEND_EMAIL", EmailSubject: "x", DueIn: -1}, nil); err == nil || !strings.Contains(err.Error(), "--email-to") {
		t.Fatalf("got %v", err)
	}
}

func TestMergeActionHTTPKeepsHeadersAndAuth(t *testing.T) {
	ex := parseExisting(t, `{"type":"MAKE_HTTP_REQUEST","httpOption":{"url":"https://old","method":"POST","contentType":"JSON","headers":[{"key":"A","value":"B"}],"authorizationType":"BEARER_TOKEN","authorizationBearerToken":"tok"}}`)
	a, err := mergeAction(1, actionFlags{HttpURL: "https://new", DueIn: -1}, ex)
	if err != nil {
		t.Fatal(err)
	}
	o := a.HttpOption
	if o.URL != "https://new" || o.Method != "POST" || o.ContentType != "JSON" || len(o.Headers) != 1 || o.AuthorizationBearerToken != "tok" {
		t.Fatalf("unexpected %+v", o)
	}
}

func TestMergeTriggerColorOnly(t *testing.T) {
	ex := &existingAutomation{}
	ex.Trigger.Type = "TAG_ADDED"
	ex.Trigger.Tags = []existingID{{ID: "t1"}}
	tr, err := mergeTrigger(triggerFlags{Color: "red"}, ex)
	if err != nil || tr.Type != "TAG_ADDED" || *tr.Color != "red" || tr.TagIDs[0] != "t1" {
		t.Fatalf("got %+v err %v", tr, err)
	}
}

func TestValidateCreateActions(t *testing.T) {
	if err := validateCreateActions([]CreateAutomationActionInput{{Type: "ADD_COLOR"}, {Type: "SEND_EMAIL"}}); err == nil {
		t.Fatal("expected email error")
	}
	if err := validateCreateActions([]CreateAutomationActionInput{{Type: "MAKE_HTTP_REQUEST"}}); err == nil {
		t.Fatal("expected http error")
	}
	if err := validateCreateActions([]CreateAutomationActionInput{{Type: "ADD_COLOR"}}); err != nil {
		t.Fatal(err)
	}
}

func TestMergeActionAuthValueOnlyRotatesToken(t *testing.T) {
	ex := parseExisting(t, `{"type":"MAKE_HTTP_REQUEST","httpOption":{"url":"https://old","method":"POST","authorizationType":"BEARER_TOKEN","authorizationBearerToken":"tok"}}`)
	a, err := mergeAction(1, actionFlags{HttpAuthValue: "NEW", DueIn: -1}, ex)
	if err != nil {
		t.Fatal(err)
	}
	if a.HttpOption.AuthorizationType != "BEARER_TOKEN" || a.HttpOption.AuthorizationBearerToken != "NEW" {
		t.Fatalf("unexpected %+v", a.HttpOption)
	}
}

func TestMergeActionKeepsCopyChecklistAndCustomField(t *testing.T) {
	ex := parseExisting(t, `{"type":"COPY_TODO","customField":{"id":"cf1"},"customFieldOptions":[{"id":"o1"}],"portableDocument":{"id":"pd1"},"metadata":{"copyTodoOptions":["TAGS"],"checklists":[{"title":"C","position":1}]}}`)
	a, err := mergeAction(1, actionFlags{Color: "red", DueIn: 3}, ex)
	if err != nil {
		t.Fatal(err)
	}
	if a.CustomFieldID != "cf1" || len(a.CustomFieldOptionIDs) != 1 || a.PortableDocumentID != "pd1" ||
		a.Metadata == nil || len(a.Metadata.CopyTodoOptions) != 1 || len(a.Metadata.Checklists) != 1 {
		t.Fatalf("unexpected %+v", a)
	}
}

func TestMergeTriggerKeepsCustomFieldAndTodos(t *testing.T) {
	var ex existingAutomation
	if err := json.Unmarshal([]byte(`{"trigger":{"type":"CUSTOM_FIELD_ADDED","customField":{"id":"cf1"},"customFieldOptions":[{"id":"o1"}],"todos":[{"id":"t1"}]}}`), &ex); err != nil {
		t.Fatal(err)
	}
	tr, err := mergeTrigger(triggerFlags{Color: "blue"}, &ex)
	if err != nil {
		t.Fatal(err)
	}
	if tr.CustomFieldID != "cf1" || len(tr.CustomFieldOptionIDs) != 1 || len(tr.TodoIDs) != 1 {
		t.Fatalf("unexpected %+v", tr)
	}
}
