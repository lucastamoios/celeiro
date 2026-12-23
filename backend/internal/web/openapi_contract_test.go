package web

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/catrutech/celeiro/internal/application"
	"github.com/catrutech/celeiro/internal/config"
	"github.com/catrutech/celeiro/pkg/logging"
	celeiroOtel "github.com/catrutech/celeiro/pkg/otel"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

const openAPIContractPath = "../../docs/openapi.yaml"

func TestOpenAPIContract_IsValid(t *testing.T) {
	doc := loadOpenAPIContract(t)

	require.Equal(t, "3.1.2", doc.OpenAPI)
	require.NoError(t, doc.Validate(context.Background()))

	seenOperationIDs := make(map[string]string)
	for path, pathItem := range doc.Paths.Map() {
		for method, operation := range pathItem.Operations() {
			require.NotEmptyf(t, operation.OperationID, "%s %s must declare operationId", method, path)
			if previous, exists := seenOperationIDs[operation.OperationID]; exists {
				t.Fatalf("operationId %q is duplicated by %s %s and %s", operation.OperationID, method, path, previous)
			}
			seenOperationIDs[operation.OperationID] = fmt.Sprintf("%s %s", method, path)
		}
	}
}

func TestOpenAPIContract_CoversRegisteredRoutes(t *testing.T) {
	doc := loadOpenAPIContract(t)
	router := NewRouter(
		&application.Application{},
		&logging.TestLogger{},
		&config.Config{},
		&celeiroOtel.Provider{},
	)

	var registered []string
	err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method != http.MethodOptions {
			registered = append(registered, routeKey(method, route))
		}
		return nil
	})
	require.NoError(t, err)

	var documented []string
	for path, pathItem := range doc.Paths.Map() {
		for method := range pathItem.Operations() {
			documented = append(documented, routeKey(method, path))
		}
	}

	sort.Strings(registered)
	sort.Strings(documented)
	require.Equal(t, registered, documented, "OpenAPI operations must match the routes registered by Chi")
}

func TestOpenAPIContract_DocumentsRouteSecurity(t *testing.T) {
	doc := loadOpenAPIContract(t)

	for path, pathItem := range doc.Paths.Map() {
		for method, operation := range pathItem.Operations() {
			requiredSchemes := []string{}
			switch {
			case strings.HasPrefix(path, "/financial/"):
				requiredSchemes = []string{"bearerAuth", "activeOrganization"}
			case strings.HasPrefix(path, "/accounts/") ||
				strings.HasPrefix(path, "/organizations/") ||
				strings.HasPrefix(path, "/backoffice/"):
				requiredSchemes = []string{"bearerAuth"}
			}

			if len(requiredSchemes) == 0 {
				require.Nilf(t, operation.Security, "%s %s must remain public", method, path)
				continue
			}

			require.NotNilf(t, operation.Security, "%s %s must declare security", method, path)
			require.Lenf(t, *operation.Security, 1, "%s %s must require all schemes together", method, path)
			for _, scheme := range requiredSchemes {
				_, exists := (*operation.Security)[0][scheme]
				require.Truef(t, exists, "%s %s must require %s", method, path, scheme)
			}
			require.Lenf(t, (*operation.Security)[0], len(requiredSchemes), "%s %s declares unexpected security schemes", method, path)
		}
	}
}

func loadOpenAPIContract(t *testing.T) *openapi3.T {
	t.Helper()

	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = false
	doc, err := loader.LoadFromFile(openAPIContractPath)
	require.NoError(t, err)
	return doc
}

func routeKey(method, path string) string {
	return strings.ToUpper(method) + " " + path
}
