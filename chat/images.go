package chat

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"digital-aristotle/claude"
	"digital-aristotle/web"
)

// A picture pasted in the field is sent to the server first, kept beside the conversation under the
// hash of its content, and named in the message that goes with it. Claude receives it with the
// message; the page shows it in the bubble of the question.

const (
	// maxImage is the size of one picture. The page shrinks a bigger one before sending it; the API
	// takes 5 MB per picture once in base64.
	maxImage = 3_750_000
	// maxImages is how many go with one message.
	maxImages = 5
)

// imageTypes are the formats Claude reads, with the extension they are kept under.
var imageTypes = map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}

var imageName = regexp.MustCompile(`^[0-9a-f]{32}\.(png|jpg|gif|webp)$`)

// images is the folder of the pictures of a conversation.
func (c *conversation) images() string { return strings.TrimSuffix(c.file, ".json") + ".images" }

// upload keeps a pasted picture and answers its name, as JSON.
func (s *Service) upload(w http.ResponseWriter, r *http.Request) {
	c := s.request(w, r)
	if c == nil {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImage+64<<10)
	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Image trop grande ou illisible.", http.StatusRequestEntityTooLarge)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxImage+1))
	if err != nil || len(data) > maxImage {
		http.Error(w, "Image trop grande.", http.StatusRequestEntityTooLarge)
		return
	}
	ext, ok := imageTypes[http.DetectContentType(data)]
	if !ok {
		http.Error(w, "Seules les images PNG, JPEG, GIF et WebP passent.", http.StatusUnsupportedMediaType)
		return
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:16]) + ext
	dir := c.images()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		web.Fail(w, r, err)
		return
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		web.Fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"name": name})
}

// image serves a picture of the conversation.
func (s *Service) image(w http.ResponseWriter, r *http.Request) {
	c := s.request(w, r)
	if c == nil {
		return
	}
	name := r.PathValue("name")
	if !imageName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable") // named by its content
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, filepath.Join(c.images(), name))
}

// attached keeps, of the names a message came with, the pictures that exist.
func (c *conversation) attached(names string) []string {
	var out []string
	for _, n := range strings.Split(names, ",") {
		n = strings.TrimSpace(n)
		if !imageName.MatchString(n) || len(out) == maxImages {
			continue
		}
		if _, err := os.Stat(filepath.Join(c.images(), n)); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// load reads the pictures named for Claude.
func (c *conversation) load(names []string) ([]claude.Image, error) {
	var out []claude.Image
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(c.images(), n))
		if err != nil {
			return nil, err
		}
		media := ""
		for t, ext := range imageTypes {
			if strings.HasSuffix(n, ext) {
				media = t
			}
		}
		if media == "" {
			return nil, errors.New("chat: unknown image type " + n)
		}
		out = append(out, claude.Image{MediaType: media, Data: data})
	}
	return out, nil
}
