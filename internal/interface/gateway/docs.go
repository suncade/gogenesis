package gateway

import (
	"encoding/json"
	"net/http"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	// openAPIFilePath is the fixed path where OpenAPI 3.0 specification file is generated
	// This path must match the output path in Makefile's proto-gen-all target
	// Note: solo-io/protoc-gen-openapi generates YAML by default, which we convert to JSON for web serving
	openAPIFilePath     = "api/openapi/openapi.json"
	openAPIFilePathYAML = "api/openapi/openapi.yaml"
)

// injectJWTSecurity inject JWT Bearer security scheme into OpenAPI spec, so that Swagger UI displays Authorize and carries Authorization header with requests
func injectJWTSecurity(spec map[string]interface{}) {
	if spec == nil {
		return
	}
	components, _ := spec["components"].(map[string]interface{})
	if components == nil {
		components = make(map[string]interface{})
		spec["components"] = components
	}
	components["securitySchemes"] = map[string]interface{}{
		"bearerAuth": map[string]interface{}{
			"type":         "http",
			"scheme":       "bearer",
			"bearerFormat": "JWT",
			"description":  "Login 获取 access_token 后填入，或直接填 Bearer <token>",
		},
	}
	spec["security"] = []interface{}{
		map[string]interface{}{"bearerAuth": []interface{}{}},
	}
}

// setupDocsRoutes configures routes for OpenAPI documentation and Swagger UI
// This is part of the interface/transport layer (Clean Architecture) and is responsible
// for serving API documentation to external consumers (frontend, developers, etc.)
func setupDocsRoutes(mux *http.ServeMux) {
	// Serve OpenAPI JSON file
	// Path: /openapi.json
	// Used by: Swagger UI, frontend code generators (openapi-generator), API clients
	mux.HandleFunc("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		// Try JSON first, then YAML (solo-io/protoc-gen-openapi generates YAML by default)
		data, err := os.ReadFile(openAPIFilePath)
		if err != nil && os.IsNotExist(err) {
			// Fallback to YAML if JSON doesn't exist
			data, err = os.ReadFile(openAPIFilePathYAML)
			if err != nil {
				if os.IsNotExist(err) {
					http.Error(w, "OpenAPI spec not found. Please run: make proto-gen-all", http.StatusNotFound)
					return
				}
				http.Error(w, "Failed to read OpenAPI spec: "+err.Error(), http.StatusInternalServerError)
				return
			}
			// Convert YAML to JSON
			var yamlData interface{}
			if err := yaml.Unmarshal(data, &yamlData); err != nil {
				http.Error(w, "Invalid OpenAPI YAML: "+err.Error(), http.StatusInternalServerError)
				return
			}
			data, err = json.Marshal(yamlData)
			if err != nil {
				http.Error(w, "Failed to convert YAML to JSON: "+err.Error(), http.StatusInternalServerError)
				return
			}
		} else if err != nil {
			http.Error(w, "Failed to read OpenAPI spec: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Validate and parse to inject JWT security (Swagger UI Authorize)
		var jsonData map[string]interface{}
		if err := json.Unmarshal(data, &jsonData); err != nil {
			http.Error(w, "Invalid OpenAPI JSON: "+err.Error(), http.StatusInternalServerError)
			return
		}
		injectJWTSecurity(jsonData)

		out, err := json.Marshal(jsonData)
		if err != nil {
			http.Error(w, "Failed to marshal OpenAPI: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Write(out)
	})

	// Serve Swagger UI page
	// Path: /api/docs
	// Used by: Developers for interactive API testing and documentation viewing
	mux.HandleFunc("/api/docs", func(w http.ResponseWriter, r *http.Request) {
		swaggerUIHTML := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css" />
    <style>
        html {
            box-sizing: border-box;
            overflow: -moz-scrollbars-vertical;
            overflow-y: scroll;
        }
        *, *:before, *:after {
            box-sizing: inherit;
        }
        body {
            margin:0;
            background: #fafafa;
        }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: "/openapi.json",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(swaggerUIHTML))
	})
}
