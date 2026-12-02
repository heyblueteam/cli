package automations

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/heyblueteam/cli/common"
)

// The editAutomation mutation replaces the whole trigger and actions, and the
// input requires `type` (and non-null email/HTTP fields). To support partial
// updates, flags are merged over the stored automation before sending.

type existingID struct {
	ID string `json:"id"`
}

type existingAutomation struct {
	ID      string `json:"id"`
	Trigger struct {
		Type     string  `json:"type"`
		Color    *string `json:"color"`
		Metadata *struct {
			IncompleteOnly *bool `json:"incompleteOnly"`
		} `json:"metadata"`
		TodoList           *existingID  `json:"todoList"`
		Tags               []existingID `json:"tags"`
		Assignees          []existingID `json:"assignees"`
		CustomField        *existingID  `json:"customField"`
		CustomFieldOptions []existingID `json:"customFieldOptions"`
		Todos              []existingID `json:"todos"`
	} `json:"trigger"`
	Actions []existingAction `json:"actions"`
}

type existingAction struct {
	Type               string       `json:"type"`
	DuedIn             *int         `json:"duedIn"`
	Color              *string      `json:"color"`
	AssigneeTriggerer  *string      `json:"assigneeTriggerer"`
	TodoList           *existingID  `json:"todoList"`
	Tags               []existingID `json:"tags"`
	Assignees          []existingID `json:"assignees"`
	CustomField        *existingID  `json:"customField"`
	CustomFieldOptions []existingID `json:"customFieldOptions"`
	PortableDocument   *existingID  `json:"portableDocument"`
	Metadata           *struct {
		CopyTodoOptions []string                   `json:"copyTodoOptions"`
		Checklists      []AutomationChecklistInput `json:"checklists"`
		Email           *struct {
			From        *string                          `json:"from"`
			To          []string                         `json:"to"`
			Cc          []string                         `json:"cc"`
			Bcc         []string                         `json:"bcc"`
			ReplyTo     []string                         `json:"replyTo"`
			Subject     string                           `json:"subject"`
			Content     string                           `json:"content"`
			Attachments []AutomationEmailAttachmentInput `json:"attachments"`
		} `json:"email"`
	} `json:"metadata"`
	HttpOption *struct {
		URL                      string               `json:"url"`
		Method                   string               `json:"method"`
		ContentType              *string              `json:"contentType"`
		Headers                  []HttpHeaderInput    `json:"headers"`
		Parameters               []HttpParameterInput `json:"parameters"`
		Body                     *string              `json:"body"`
		AuthorizationType        *string              `json:"authorizationType"`
		AuthorizationBearerToken *string              `json:"authorizationBearerToken"`
		AuthorizationBasicAuth   *HttpBasicAuthInput  `json:"authorizationBasicAuth"`
		AuthorizationApiKey      *HttpApiKeyInput     `json:"authorizationApiKey"`
	} `json:"httpOption"`
}

func existingIDs(ids []existingID) []string {
	out := make([]string, 0, len(ids))
	for _, i := range ids {
		out = append(out, i.ID)
	}
	return out
}

func strOr(p *string, def string) string {
	if p != nil {
		return *p
	}
	return def
}

// fetchExistingAutomation reads one automation (read-only query) by paging automationList.
func fetchExistingAutomation(client *common.Client, id string) (*existingAutomation, error) {
	const pageSize = 100
	for skip := 0; ; skip += pageSize {
		query := fmt.Sprintf(`
		query AutomationForUpdate {
			automationList(skip: %d, take: %d) {
				totalCount
				items {
					id
					trigger {
						type
						color
						metadata { ... on AutomationTriggerMetadataTodoOverdue { incompleteOnly } }
						todoList { id }
						tags { id }
						assignees { id }
						customField { id }
						customFieldOptions { id }
						todos { id }
					}
					actions {
						type
						duedIn
						color
						assigneeTriggerer
						todoList { id }
						tags { id }
						assignees { id }
						customField { id }
						customFieldOptions { id }
						portableDocument { id }
						metadata {
							... on AutomationActionMetadataCopyTodo { copyTodoOptions }
							... on AutomationActionMetadataCreateChecklist {
								checklists { title position checklistItems { title position duedIn assigneeIds } }
							}
							... on AutomationActionMetadataSendEmail {
								email { from to cc bcc replyTo subject content attachments { uid name size type extension } }
							}
						}
						httpOption {
							url method contentType body authorizationType authorizationBearerToken
							headers { key value }
							parameters { key value }
							authorizationBasicAuth { username password }
							authorizationApiKey { key value passBy }
						}
					}
				}
			}
		}`, skip, pageSize)
		result, err := client.ExecuteQuery(query, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to read existing automation: %w", err)
		}
		raw, err := json.Marshal(result)
		if err != nil {
			return nil, err
		}
		var resp struct {
			AutomationList struct {
				TotalCount int                  `json:"totalCount"`
				Items      []existingAutomation `json:"items"`
			} `json:"automationList"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return nil, fmt.Errorf("failed to parse existing automation: %w", err)
		}
		for i := range resp.AutomationList.Items {
			if resp.AutomationList.Items[i].ID == id {
				return &resp.AutomationList.Items[i], nil
			}
		}
		if len(resp.AutomationList.Items) < pageSize || skip+pageSize >= resp.AutomationList.TotalCount {
			return nil, fmt.Errorf("automation %s not found in workspace", id)
		}
	}
}

type triggerFlags struct {
	Type, TodoList, Tags, Assignees, Color, IncompleteOnly string
}

func (f triggerFlags) provided() bool {
	return f.Type != "" || f.TodoList != "" || f.Tags != "" || f.Assignees != "" || f.Color != "" || f.IncompleteOnly != ""
}

// mergeTrigger builds the trigger input from flags, filling anything unset from the stored trigger.
func mergeTrigger(f triggerFlags, ex *existingAutomation) (*CreateAutomationTriggerInput, error) {
	typ := f.Type
	if typ == "" {
		if ex == nil {
			return nil, fmt.Errorf("--trigger-type is required")
		}
		typ = ex.Trigger.Type
	}
	same := ex != nil && ex.Trigger.Type == typ
	t := &CreateAutomationTriggerInput{Type: typ, TodoListID: f.TodoList}
	if f.Color != "" {
		c := f.Color
		t.Color = &c
	} else if same && ex.Trigger.Color != nil {
		c := *ex.Trigger.Color
		t.Color = &c
	}
	switch f.IncompleteOnly {
	case "":
		if same && ex.Trigger.Metadata != nil && ex.Trigger.Metadata.IncompleteOnly != nil {
			v := *ex.Trigger.Metadata.IncompleteOnly
			t.Metadata = &AutomationTriggerMetadataInput{IncompleteOnly: &v}
		}
	case "true", "false":
		v := f.IncompleteOnly == "true"
		t.Metadata = &AutomationTriggerMetadataInput{IncompleteOnly: &v}
	default:
		return nil, fmt.Errorf("--trigger-incomplete-only must be 'true' or 'false', got: %s", f.IncompleteOnly)
	}
	if f.Tags != "" {
		t.TagIDs = strings.Split(f.Tags, ",")
	} else if same && len(ex.Trigger.Tags) > 0 {
		t.TagIDs = existingIDs(ex.Trigger.Tags)
	}
	if f.Assignees != "" {
		t.AssigneeIDs = strings.Split(f.Assignees, ",")
	} else if same && len(ex.Trigger.Assignees) > 0 {
		t.AssigneeIDs = existingIDs(ex.Trigger.Assignees)
	}
	if t.TodoListID == "" && same && ex.Trigger.TodoList != nil {
		t.TodoListID = ex.Trigger.TodoList.ID
	}
	if same {
		if ex.Trigger.CustomField != nil {
			t.CustomFieldID = ex.Trigger.CustomField.ID
		}
		if len(ex.Trigger.CustomFieldOptions) > 0 {
			t.CustomFieldOptionIDs = existingIDs(ex.Trigger.CustomFieldOptions)
		}
		if len(ex.Trigger.Todos) > 0 {
			t.TodoIDs = existingIDs(ex.Trigger.Todos)
		}
	}
	return t, nil
}

type actionFlags struct {
	Type, Color, TodoList, Tags, Assignees               string
	DueIn                                                int // -1 = unset
	EmailFrom, EmailTo, EmailSubject, EmailContent       string
	HttpURL, HttpMethod, HttpContentType, HttpBody       string
	HttpHeaders, HttpParams, HttpAuthType, HttpAuthValue string
}

func (f actionFlags) provided() bool {
	return f.Type != "" || f.Color != "" || f.TodoList != "" || f.Tags != "" || f.Assignees != "" || f.DueIn != -1 ||
		f.EmailFrom != "" || f.EmailTo != "" || f.EmailSubject != "" || f.EmailContent != "" ||
		f.HttpURL != "" || f.HttpMethod != "" || f.HttpContentType != "" || f.HttpBody != "" ||
		f.HttpHeaders != "" || f.HttpParams != "" || f.HttpAuthType != "" || f.HttpAuthValue != ""
}

// mergeAction builds one action input from flags, filling anything unset from
// the stored action at the same position (when its type is unchanged).
func mergeAction(n int, f actionFlags, ex *existingAction) (CreateAutomationActionInput, error) {
	typ := f.Type
	if typ == "" {
		if ex == nil {
			return CreateAutomationActionInput{}, fmt.Errorf("action %d: no existing action at this position, so --action%d-type is required (use --action-type for action 1)", n, n)
		}
		typ = ex.Type
	}
	same := ex != nil && ex.Type == typ
	var hasEmail, hasHTTP bool
	if same {
		hasEmail = ex.Metadata != nil && ex.Metadata.Email != nil
		hasHTTP = ex.HttpOption != nil
		if f.Color == "" && ex.Color != nil {
			f.Color = *ex.Color
		}
		if f.TodoList == "" && ex.TodoList != nil {
			f.TodoList = ex.TodoList.ID
		}
		if f.Tags == "" {
			f.Tags = strings.Join(existingIDs(ex.Tags), ",")
		}
		if f.Assignees == "" {
			f.Assignees = strings.Join(existingIDs(ex.Assignees), ",")
		}
		if f.DueIn == -1 && ex.DuedIn != nil {
			f.DueIn = *ex.DuedIn
		}
		if hasEmail {
			e := ex.Metadata.Email
			if f.EmailFrom == "" {
				f.EmailFrom = strOr(e.From, "")
			}
			if f.EmailTo == "" {
				f.EmailTo = strings.Join(e.To, ",")
			}
			if f.EmailSubject == "" {
				f.EmailSubject = e.Subject
			}
			if f.EmailContent == "" {
				f.EmailContent = e.Content
			}
		}
		if hasHTTP {
			h := ex.HttpOption
			if f.HttpURL == "" {
				f.HttpURL = h.URL
			}
			if f.HttpMethod == "" {
				f.HttpMethod = h.Method
			}
			if f.HttpContentType == "" {
				f.HttpContentType = strOr(h.ContentType, "")
			}
			if f.HttpBody == "" {
				f.HttpBody = strOr(h.Body, "")
			}
		}
	}

	// Rotating only the auth value keeps the stored auth type.
	if same && hasHTTP && f.HttpAuthValue != "" && f.HttpAuthType == "" && ex.HttpOption.AuthorizationType != nil {
		f.HttpAuthType = *ex.HttpOption.AuthorizationType
	}

	a := buildCreateAction(typ, f.Color, f.TodoList, f.Tags, f.Assignees,
		f.EmailFrom, f.EmailTo, f.EmailSubject, f.EmailContent,
		f.HttpURL, f.HttpMethod, f.HttpContentType, f.HttpBody,
		f.HttpHeaders, f.HttpParams, f.HttpAuthType, f.HttpAuthValue)
	if f.DueIn != -1 {
		d := f.DueIn
		a.DuedIn = &d
	}

	if same {
		if ex.AssigneeTriggerer != nil {
			v := *ex.AssigneeTriggerer
			a.AssigneeTriggerer = &v
		}
		if ex.CustomField != nil {
			a.CustomFieldID = ex.CustomField.ID
		}
		if len(ex.CustomFieldOptions) > 0 {
			a.CustomFieldOptionIDs = existingIDs(ex.CustomFieldOptions)
		}
		if ex.PortableDocument != nil {
			a.PortableDocumentID = ex.PortableDocument.ID
		}
		if ex.Metadata != nil && (len(ex.Metadata.CopyTodoOptions) > 0 || len(ex.Metadata.Checklists) > 0) {
			if a.Metadata == nil {
				a.Metadata = &AutomationActionMetadataInput{}
			}
			if len(ex.Metadata.CopyTodoOptions) > 0 {
				a.Metadata.CopyTodoOptions = ex.Metadata.CopyTodoOptions
			}
			if len(ex.Metadata.Checklists) > 0 {
				a.Metadata.Checklists = ex.Metadata.Checklists
			}
		}
		if hasEmail && a.Metadata != nil && a.Metadata.Email != nil {
			e := ex.Metadata.Email
			em := a.Metadata.Email
			if len(e.Cc) > 0 {
				em.Cc = e.Cc
			}
			if len(e.Bcc) > 0 {
				em.Bcc = e.Bcc
			}
			if len(e.ReplyTo) > 0 {
				em.ReplyTo = e.ReplyTo
			}
			if len(e.Attachments) > 0 {
				em.Attachments = e.Attachments
			}
		}
		if hasHTTP && a.HttpOption != nil {
			h := ex.HttpOption
			o := a.HttpOption
			if f.HttpHeaders == "" {
				o.Headers = h.Headers
			}
			if f.HttpParams == "" {
				o.Parameters = h.Parameters
			}
			if f.HttpAuthType == "" && h.AuthorizationType != nil {
				o.AuthorizationType = *h.AuthorizationType
				o.AuthorizationBearerToken = strOr(h.AuthorizationBearerToken, "")
				o.AuthorizationBasicAuth = h.AuthorizationBasicAuth
				o.AuthorizationApiKey = h.AuthorizationApiKey
			}
		}
	}

	switch typ {
	case "SEND_EMAIL":
		if a.Metadata == nil || a.Metadata.Email == nil {
			return a, fmt.Errorf("action %d: --email-to is required for SEND_EMAIL actions", n)
		}
	case "MAKE_HTTP_REQUEST":
		if a.HttpOption == nil {
			return a, fmt.Errorf("action %d: --http-url is required for MAKE_HTTP_REQUEST actions", n)
		}
		if a.HttpOption.Method == "" {
			return a, fmt.Errorf("action %d: --http-method is required for MAKE_HTTP_REQUEST actions", n)
		}
	}
	return a, nil
}
