// Command gateway-policy derives the OpenResty route policy from the public
// OpenAPI document. Only public/optional exceptions are emitted; every other
// route inherits the required default. It is intentionally a build tool: the
// generated JSON is committed and checked by make generate-check.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/goccy/go-yaml"
)

type policyOperation struct {
	Method      string `json:"method"`
	Path        string `json:"path"`
	Pattern     string `json:"pattern"`
	Mode        string `json:"mode"`
	OperationID string `json:"operationId,omitempty"`
}

type policyDocument struct {
	Source     string            `json:"source"`
	Default    string            `json:"default"`
	Operations []policyOperation `json:"operations"`
}

var httpMethods = []string{"get", "post", "put", "patch", "delete", "head", "options"}

func main() {
	input := flag.String("input", "contracts/openapi/components.yaml", "OpenAPI YAML path")
	output := flag.String("output", "deployments/openresty/lua/policy_gen.json", "generated JSON path")
	flag.Parse()

	raw, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read OpenAPI: %v\n", err)
		os.Exit(1)
	}
	doc, err := buildPolicy(raw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "build policy: %v\n", err)
		os.Exit(1)
	}
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "encode policy: %v\n", err)
		os.Exit(1)
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(*output, encoded, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write policy: %v\n", err)
		os.Exit(1)
	}
}

func buildPolicy(raw []byte) (*policyDocument, error) {
	var spec map[string]any
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return nil, err
	}
	paths, ok := spec["paths"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("OpenAPI paths missing")
	}
	rootSecurity := securityRequirements(spec["security"])

	operations := make([]policyOperation, 0, 64)
	for path, methodsRaw := range paths {
		methods, ok := methodsRaw.(map[string]any)
		if !ok {
			continue
		}
		for _, method := range httpMethods {
			operationRaw, ok := methods[method].(map[string]any)
			if !ok {
				continue
			}
			requirements := rootSecurity
			if explicit, exists := operationRaw["security"]; exists {
				requirements = securityRequirements(explicit)
			}
			mode := classifySecurity(requirements)
			if mode == "required" {
				continue
			}
			operationID, _ := operationRaw["operationId"].(string)
			operations = append(operations, policyOperation{
				Method:      strings.ToUpper(method),
				Path:        path,
				Pattern:     pathPattern(path),
				Mode:        mode,
				OperationID: operationID,
			})
		}
	}
	operations = append(operations,
		policyOperation{Method: "GET", Path: "/api/v1/health", Pattern: "^/api/v1/health$", Mode: "public", OperationID: "health"},
		policyOperation{Method: "GET", Path: "/docs", Pattern: "^/docs", Mode: "public", OperationID: "docs"},
		policyOperation{Method: "GET", Path: "/_internal_auth_state/", Pattern: "^/_internal_auth_state/", Mode: "public", OperationID: "internalAuthState"},
	)
	sort.Slice(operations, func(i, j int) bool {
		if operations[i].Path == operations[j].Path {
			return operations[i].Method < operations[j].Method
		}
		return operations[i].Path < operations[j].Path
	})
	return &policyDocument{Source: "contracts/openapi/components.yaml", Default: "required", Operations: operations}, nil
}

func securityRequirements(raw any) []map[string]any {
	items, ok := raw.([]any)
	if !ok {
		return nil
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		requirement, ok := item.(map[string]any)
		if !ok {
			continue
		}
		result = append(result, requirement)
	}
	return result
}

// classifySecurity mirrors OpenAPI security semantics:
// - []                 -> public
// - [{} ...]           -> optional
// - [{scheme: []} ...] -> required
func classifySecurity(requirements []map[string]any) string {
	if len(requirements) == 0 {
		return "public"
	}
	for _, requirement := range requirements {
		if len(requirement) == 0 {
			return "optional"
		}
	}
	return "required"
}

func pathPattern(path string) string {
	segments := strings.Split(path, "/")
	for index, segment := range segments {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			segments[index] = "[^/]+"
			continue
		}
		segments[index] = regexp.QuoteMeta(segment)
	}
	return "^/api/v1" + strings.Join(segments, "/") + "$"
}
