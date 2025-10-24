package mangopay

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"testing"
	"time"
)

var hook_state = map[string]map[string]interface{}{
	"hook_m_01HZFZR3JDJS2V7DAXJS1KY1N2": {
		"Url":          "https://mangopay.com/docs/please-ignore",
		"Status":       "ENABLED",
		"Validity":     "VALID",
		"EventType":    "TRANSFER_NORMAL_CREATED",
		"Id":           "hook_m_01HZFZR3JDJS2V7DAXJS1KY1N2",
		"Tag":          "Custom metadata",
		"CreationDate": 1682327884,
	},
	"hook_m_02HZFZR3JDJS2V7DAXJS1KY1N2": {
		"Url":          "https://mangopay.com/docs/please-ignore",
		"Status":       "DISABLED",
		"Validity":     "VALID",
		"EventType":    "TRANSFER_NORMAL_SUCCEEDED",
		"Id":           "hook_m_02HZFZR3JDJS2V7DAXJS1KY1N2",
		"Tag":          "Custom metadata",
		"CreationDate": 1682328762,
	},
	"hook_m_03HZFZR3JDJS2V7DAXJS1KY1N2": {
		"Url":          "https://mangopay.com/docs/please-ignore",
		"Status":       "ENABLED",
		"Validity":     "INVALID",
		"EventType":    "TRANSFER_NORMAL_FAILED",
		"Id":           "hook_m_03HZFZR3JDJS2V7DAXJS1KY1N2",
		"Tag":          nil,
		"CreationDate": 1682342106,
	},
}

var mappings = map[string]map[string]interface{}{
	"POST_/oauth/token": {
		"access_token": "bd1db477590e4456b7e4e063c6e6998c",
		"token_type":   "Bearer",
		"expires_in":   3600,
	},
}

var errors = map[string]map[string]interface{}{
	"wrong_status": {
		"Message": "One or several required parameters are missing or incorrect. An incorrect resource ID also raises this kind of error.",
		"Type":    "param_error",
		"Id":      "2d1a2486-136d-427d-b9dd-04fbe0bc6d2d#1737096517",
		"Date":    1737096519,
		"errors": map[string]interface{}{
			"Status": "DISABLE is not a valid Status.",
		},
	},
	"event_type_required": {
		"Message": "One or several required parameters are missing or incorrect. An incorrect resource ID also raises this kind of error.",
		"Type":    "param_error",
		"Id":      "cda8c63d-4c91-4133-a29e-b0cff668e3b7",
		"Date":    1737099585.0,
		"errors": map[string]interface{}{
			"EventType": "The EventType field is required.",
		},
	},
	"hook_already_registered": {
		"Message": "One or several required parameters are missing or incorrect. An incorrect resource ID also raises this kind of error.",
		"Type":    "param_error",
		"Id":      "e8d4983d-03ee-408b-9d1a-ee5c6920fe29#1757780176",
		"Date":    1757780177,
		"errors": map[string]interface{}{
			"EventType": "A hook has already been registered for this EventType",
		},
	},
}

func NewMockServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("io.ReadAll(r.Body) == %v, %v, want _, <nil>", body, err)
		}
		if err := r.Body.Close(); err != nil {
			t.Errorf("r.Body.Close() == %v, want <nil>", err)
		}

		var bodyMap map[string]interface{}
		if r.Header.Get("Content-Type") == "application/json" {
			err = json.Unmarshal(body, &bodyMap)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		} else {
			bodyMap = make(map[string]interface{})
		}

		var content any

		if strings.HasPrefix(r.URL.Path, "/test/hooks") {
			switch r.Method {
			case "POST":

				var existing_hook_id any
				for _, h := range hook_state {
					if h["EventType"] == bodyMap["EventType"] {
						existing_hook_id = h["Id"]
						break
					}
				}

				if existing_hook_id != nil {
					content = errors["hook_already_registered"]
					w.WriteHeader(http.StatusBadRequest)
					break
				}

				if bodyMap["EventType"] == nil || bodyMap["EventType"] == "" {
					content = errors["event_type_required"]
					w.WriteHeader(http.StatusBadRequest)
					break
				}

				id, err := generateRandomID()
				if err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}

				bodyMap["Id"] = id
				bodyMap["Status"] = "ENABLED"
				bodyMap["Validity"] = "VALID"
				bodyMap["CreationDate"] = time.Now().Unix()

				hook_state[id] = bodyMap
				content = bodyMap

			case "GET":
				if r.URL.Path == "/test/hooks" {
					// Create a slice to hold the values
					var hooks []map[string]interface{}
					for _, hook := range hook_state {
						hooks = append(hooks, hook)
						content = hooks
					}
				} else {
					// Get the last part of the URL path
					id := path.Base(r.URL.Path)

					content = hook_state[id]
				}

			case "PUT":
				// Get the last part of the URL path
				id := path.Base(r.URL.Path)

				hook := hook_state[id]
				if hook != nil {

					if bodyMap["Status"] != nil {
						// This is a validation done at Mangopay API level
						if bodyMap["Status"] == "DISABLED" || bodyMap["Status"] == "ENABLED" {
							hook["Status"] = bodyMap["Status"]
						} else {
							content = errors["wrong_status"]
							w.WriteHeader(http.StatusBadRequest)
							break
						}
					}

					url, ok := bodyMap["Url"].(string)
					if !ok {
						http.Error(w, "Url parameter is not of type string", http.StatusBadRequest)
						return
					}

					if isValidURL(url) {
						hook["Url"] = bodyMap["Url"]
					}

					hook["Tag"] = bodyMap["Tag"]
					content = hook
				}

			case "DEL":
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}

		} else {
			content = mappings[r.Method+"_"+r.URL.Path]
		}

		if content == nil {
			content = map[string]any{"error": "not found"}
			w.WriteHeader(http.StatusNotFound)
		}

		contentString, err := json.Marshal(content)
		if err != nil {
			fmt.Println("Error marshaling map:", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		_, err = w.Write(contentString)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}))
}

func generateRandomID() (string, error) {
	// Generate 16 random bytes
	randomBytes := make([]byte, 16)
	_, err := rand.Read(randomBytes)
	if err != nil {
		return "", err
	}

	// Encode the random bytes in base32
	encoded := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(randomBytes)

	// Format the ID
	id := fmt.Sprintf("hook_m_%s", strings.ToUpper(encoded))

	return id, nil
}

func isValidURL(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
