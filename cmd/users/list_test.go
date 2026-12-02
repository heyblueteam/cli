package users

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heyblueteam/cli/common"
)

func testClient(t *testing.T, handler http.HandlerFunc) *common.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return common.NewClient(&common.Config{APIUrl: srv.URL, ClientID: "id", AuthToken: "secret"})
}

func TestGetProjectUsersRequestAndDecode(t *testing.T) {
	var got common.GraphQLRequest
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"data":{"projectUserList":{"users":[{"id":"u1","email":"a@x.io","fullName":"A B"}],"totalCount":7}}}`))
	})

	users, total, err := getProjectUsers(c, "p1", 5, "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || users[0].ID != "u1" || total != 7 {
		t.Fatalf("unexpected result: %+v total=%d", users, total)
	}
	if !strings.Contains(got.Query, "projectUserList") || strings.Contains(got.Query, "items") {
		t.Fatalf("query must use projectUserList/users, got %s", got.Query)
	}
	if got.Variables["projectId"] != "p1" || got.Variables["search"] != "a" || got.Variables["first"] != float64(5) {
		t.Fatalf("unexpected variables: %+v", got.Variables)
	}
}

func TestGetProjectUsersOmitsSearchWhenEmpty(t *testing.T) {
	var got common.GraphQLRequest
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"data":{"projectUserList":{"users":[],"totalCount":0}}}`))
	})
	if _, _, err := getProjectUsers(c, "p1", 5, ""); err != nil {
		t.Fatal(err)
	}
	if v, ok := got.Variables["search"]; ok && v != nil {
		t.Fatalf("search should be null/absent, got %v", v)
	}
}

func TestGetProjectUsersSurfacesGraphQLError(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[{"message":"Project was not found"}]}`))
	})
	_, _, err := getProjectUsers(c, "nope", 5, "")
	if err == nil || !strings.Contains(err.Error(), "Project was not found") {
		t.Fatalf("expected real GraphQL error, got %v", err)
	}
}

func TestGetCompanyUsersRequestAndError(t *testing.T) {
	var got common.GraphQLRequest
	fail := false
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		if fail {
			w.Write([]byte(`{"errors":[{"message":"boom"}]}`))
			return
		}
		w.Write([]byte(`{"data":{"companyUserList":{"users":[{"id":"u2","email":"b@x.io"}],"pageInfo":{"hasNextPage":false,"endCursor":""},"totalCount":1}}}`))
	})
	users, total, err := getCompanyUsers(c, "c1", 3, "b")
	if err != nil || len(users) != 1 || total != 1 {
		t.Fatalf("got %+v %d %v", users, total, err)
	}
	if got.Variables["companyId"] != "c1" || got.Variables["search"] != "b" || strings.Contains(got.Query, "companyIds") {
		t.Fatalf("unexpected request: %+v", got)
	}
	fail = true
	if _, _, err := getCompanyUsers(c, "c1", 3, ""); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected propagated error, got %v", err)
	}
}
