package yes24

import (
	"reflect"
	"strings"
	"testing"
)

func TestExtractPreviewImages(t *testing.T) {
	// Reduced from YES24's viewer for goods 197755030.
	viewer := `<div id="book"><img alt="표지" src=""></div>
	<script>
		var cover = 'https://image.yes24.com/front.jpg';
		var pages = ["https://image.yes24.com/p2.jpg","https://image.yes24.com/p1.jpg"];
		var backCover = 'https://image.yes24.com/back.jpg';
		$('#book').bookFlip({ cover: cover, pages: pages, backCover: backCover, controls: '.yR_previewViewer' });
	</script>`
	checkPreviewImages(t, viewer, [][2]string{
		{"001.jpg", "https://image.yes24.com/front.jpg"},
		{"002.jpg", "https://image.yes24.com/p2.jpg"},
		{"003.jpg", "https://image.yes24.com/p1.jpg"},
		{"999.jpg", "https://image.yes24.com/back.jpg"},
	})
}

func TestExtractPreviewAfterLayoutChange(t *testing.T) {
	viewer := `<aside><img src="https://example.org/advert.jpg"></aside>
	<script type="application/ld+json">{"name":"bookFlip"}</script>
	<script>var pages = ['https://example.org/unrelated.jpg'];</script>
	<SCRIPT nonce="example" type="text/javascript">
		const contents = [
			'https:\/\/image.yes24.com/one.jpg?size=L',
			"https://image.yes24.com/two.png",
		];
		let cover = null;
		const settings = { /* optional front cover */ cover, 'pages': contents };
		$('.renamed-viewer').bookFlip(settings);
	</SCRIPT>`
	checkPreviewImages(t, viewer, [][2]string{
		{"001.jpg", "https://image.yes24.com/one.jpg?size=L"},
		{"002.png", "https://image.yes24.com/two.png"},
	})
}

func checkPreviewImages(t *testing.T, viewer string, want [][2]string) {
	t.Helper()
	images, err := extractPreviewImages(viewer)
	if err != nil {
		t.Fatal(err)
	}
	var got [][2]string
	for _, img := range images {
		got = append(got, [2]string{img.filename, img.url.String()})
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("images = %v, want %v", got, want)
	}
}

func TestUnrecognizedPreview(t *testing.T) {
	for _, tc := range []struct{ name, js, message string }{
		{"old viewer", "var input = { pages: {PAGE: []} };", "could not recognize"},
		{"missing pages", "$('#book').bookFlip({ cover: 'https://example.org/cover.jpg' });", "bookFlip.pages"},
		{"empty viewer", "$('#book').bookFlip({ pages: [], cover: '', backCover: null });", "no images"},
		{"invalid page", "$('#book').bookFlip({ pages: ['https://example.org/1.jpg', ''] });", "pages[1]"},
		{"unresolved back cover", "$('#book').bookFlip({ pages: [], backCover: makeCover() });", "backCover"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			images, err := extractPreviewImages("<script>" + tc.js + "</script>")
			if len(images) != 0 || err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Errorf("images = %v, error = %v, want error containing %q", images, err, tc.message)
			}
		})
	}
}
