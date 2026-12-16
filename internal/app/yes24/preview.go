package yes24

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"

	"github.com/librarios/librarios-go/internal/pkg/net"
)

type previewImage struct {
	url      *url.URL
	filename string
}

type DownloadPreviewImageListener func(filename string, total, downloaded int)

func DownloadPreviewImages(id string, dir string, listener DownloadPreviewImageListener) error {
	viewer, err := net.GetHtml(fmt.Sprintf("https://www.yes24.com/Product/Viewer/Preview/%s", id))
	if err != nil {
		return err
	}
	images, err := extractPreviewImages(viewer)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return err
	}
	for i, image := range images {
		filename := filepath.Join(dir, image.filename)
		if err := net.Download(image.url.String(), filename); err != nil {
			return fmt.Errorf("failed to download %s: %w", image.url, err)
		}
		if listener != nil {
			listener(filename, len(images), i+1)
		}
	}
	return nil
}

func newPreviewImage(rawURL string, number int) (previewImage, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return previewImage{}, fmt.Errorf("invalid preview image URL %q", rawURL)
	}
	return previewImage{url: u, filename: fmt.Sprintf("%03d%s", number, path.Ext(u.Path))}, nil
}
