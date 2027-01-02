package bitbucket

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// optionsWithContext returns a new options value of type typ (a pointer to an
// options struct) that carries ctx and passes the client's own validation.
func optionsWithContext(t *testing.T, typ reflect.Type, ctx context.Context) reflect.Value {
	t.Helper()
	opt := reflect.New(typ.Elem())
	for name, value := range map[string]interface{}{
		"Owner":       "owner",
		"RepoSlug":    "repo",
		"BranchName":  "branch",
		"Environment": &Environment{Uuid: "{env}"},
	} {
		field := opt.Elem().FieldByName(name)
		if field.IsValid() && field.Type() == reflect.TypeOf(value) {
			field.Set(reflect.ValueOf(value))
		}
	}
	if content, ok := opt.Interface().(*RepositoryContentWriteOptions); ok {
		content.Files = map[string]string{"a.txt": "a"}
	}

	withContext := opt.MethodByName("WithContext")
	require.True(t, withContext.IsValid(), "%s has no WithContext", typ)
	withContext.Call([]reflect.Value{reflect.ValueOf(ctx)})
	return opt
}

// Every API method that takes options must hand their context to the request,
// so an already canceled context has to abort the call before it is sent.
func TestWithContext_EveryMethodWithOptions(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	client, server := setupMockServer(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		respondJSON(w, http.StatusOK, paginatedResponse([]interface{}{}))
	})
	defer server.Close()
	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	services := []interface{}{
		client.Repositories,
		client.Repositories.PullRequests,
		client.Repositories.Pipelines,
		client.Repositories.Repository,
		client.Repositories.Issues,
		client.Repositories.Commits,
		client.Repositories.Diff,
		client.Repositories.BranchRestrictions,
		client.Repositories.Webhooks,
		client.Repositories.Downloads,
		client.Repositories.DeployKeys,
		client.Users.SSHKeys,
		client.Workspaces,
	}
	checked := 0
	for _, service := range services {
		value := reflect.ValueOf(service)
		for i := 0; i < value.NumMethod(); i++ {
			method := value.Type().Method(i)
			signature := value.Method(i).Type()
			var args []reflect.Value
			hasOptions := false
			for j := 0; j < signature.NumIn(); j++ {
				in := signature.In(j)
				if !hasOptions && in.Kind() == reflect.Pointer && strings.HasSuffix(in.Elem().Name(), "Options") {
					hasOptions = true
					args = append(args, optionsWithContext(t, in, canceled))
					continue
				}
				if in.Kind() == reflect.Pointer {
					args = append(args, reflect.New(in.Elem()))
					continue
				}
				args = append(args, reflect.Zero(in))
			}
			if !hasOptions {
				continue
			}

			results := value.Method(i).Call(args)

			err, _ := results[len(results)-1].Interface().(error)
			assert.ErrorIs(t, err, context.Canceled, "%s.%s", value.Type(), method.Name)
			checked++
		}
	}
	assert.Zero(t, hits.Load())
	assert.Greater(t, checked, 100)
}

func TestWithContext_CanceledBetweenPages(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var serverURL string
	var hits atomic.Int32
	client, server := setupMockServer(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 2 {
			cancel()
			<-r.Context().Done()
			return
		}
		page := paginatedResponse([]interface{}{"a"})
		page["next"] = serverURL + "/2.0/next"
		respondJSON(w, http.StatusOK, page)
	})
	defer server.Close()
	serverURL = server.URL

	_, err := client.Repositories.Commits.GetCommits((&CommitsOptions{Owner: "owner", RepoSlug: "repo"}).WithContext(ctx))

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, int32(2), hits.Load())
}
