package training

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnify/server/internal/config"
)

func TestCertificateBackground(t *testing.T) {
	var picture bytes.Buffer
	if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(picture.Bytes())
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Model, Prompt, Size string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		if r.URL.Path != "/v1/images/generations" || r.Method != "POST" ||
			r.Header.Get("Authorization") != "Bearer dummy" ||
			!strings.Contains(body.Prompt, "银杏") ||
			body.Size != "1024x1536" {
			t.Error("unexpected request")
		}
		if body.Model == "bad" {
			fmt.Fprint(w, `{"data":[{"b64_json":"not-an-image"}]}`)
			return
		}
		fmt.Fprintf(w, `{"data":[{"b64_json":"%s"}]}`, encoded)
	}))
	defer provider.Close()
	cfg := config.CertificateImageConfig{
		Endpoint: provider.URL + "/v1/",
		Model:    "test",
		APIKey:   "dummy",
	}
	runtime := config.Config{CertificateImage: cfg}
	config.SetCurrent(&runtime)
	t.Cleanup(func() { config.SetCurrent(nil) })
	in := BackgroundInput{Prompt: "银杏", Portrait: true}
	ctx := context.Background()
	src, err := CertificateBackground(ctx, in)
	if err != nil || !validPicture(src) {
		t.Fatal("invalid background", err)
	}
	runtime.CertificateImage.Model = "bad"
	if _, err = CertificateBackground(ctx, in); err == nil {
		t.Fatal("malformed provider response accepted")
	}
	runtime.CertificateImage = config.CertificateImageConfig{}
	if _, err = CertificateBackground(ctx, in); err == nil {
		t.Fatal("unconfigured service accepted")
	}
}
