package yes24

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dop251/goja/ast"
	"github.com/dop251/goja/parser"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var errPreviewFormat = errors.New("could not recognize YES24 preview image list")

func extractPreviewImages(viewer string) ([]previewImage, error) {
	doc, err := html.Parse(strings.NewReader(viewer))
	if err != nil {
		return nil, err
	}

	formatErr := errPreviewFormat
	for node := range doc.Descendants() {
		if node.DataAtom != atom.Script || node.FirstChild == nil {
			continue
		}
		source := node.FirstChild.Data
		if !strings.Contains(source, "bookFlip") {
			continue
		}
		program, err := parser.ParseFile(nil, "", source, 0, parser.WithDisableSourceMaps)
		if err != nil {
			formatErr = fmt.Errorf("%w: %v", errPreviewFormat, err)
			continue
		}
		options, err := bookFlipOptions(program)
		if err != nil {
			return nil, err
		}
		if options != nil {
			return imagesFromOptions(options)
		}
	}
	return nil, formatErr
}

// Read literal data passed to bookFlip, without executing the site's scripts.
func bookFlipOptions(program *ast.Program) (map[string]ast.Expression, error) {
	bindings := make(map[string]ast.Expression)
	resolve := func(expr ast.Expression) ast.Expression {
		if id, ok := expr.(*ast.Identifier); ok {
			if value, found := bindings[id.Name.String()]; found {
				return value
			}
		}
		return expr
	}

	for _, stmt := range program.Body {
		var declarations []*ast.Binding
		switch stmt := stmt.(type) {
		case *ast.VariableStatement:
			declarations = stmt.List
		case *ast.LexicalDeclaration:
			declarations = stmt.List
		case *ast.ExpressionStatement:
			call, ok := stmt.Expression.(*ast.CallExpression)
			if !ok {
				continue
			}
			method, ok := call.Callee.(*ast.DotExpression)
			if !ok || method.Identifier.Name != "bookFlip" {
				continue
			}
			if len(call.ArgumentList) == 0 {
				return nil, errPreviewFormat
			}
			obj, ok := resolve(call.ArgumentList[0]).(*ast.ObjectLiteral)
			if !ok {
				return nil, errPreviewFormat
			}
			options := make(map[string]ast.Expression)
			for _, prop := range obj.Value {
				switch p := prop.(type) {
				case *ast.PropertyKeyed:
					if key, ok := p.Key.(*ast.StringLiteral); ok && !p.Computed {
						options[key.Value.String()] = resolve(p.Value)
					}
				case *ast.PropertyShort:
					options[p.Name.Name.String()] = resolve(&p.Name)
				}
			}
			return options, nil
		}
		for _, decl := range declarations {
			if id, ok := decl.Target.(*ast.Identifier); ok {
				bindings[id.Name.String()] = resolve(decl.Initializer)
			}
		}
	}
	return nil, nil
}

func imagesFromOptions(options map[string]ast.Expression) ([]previewImage, error) {
	pages, ok := options["pages"].(*ast.ArrayLiteral)
	if !ok {
		return nil, fmt.Errorf("%w: expected bookFlip.pages array", errPreviewFormat)
	}
	var images []previewImage
	appendImage := func(expr ast.Expression, number int, optional bool) error {
		if optional {
			switch v := expr.(type) {
			case nil, *ast.NullLiteral:
				return nil
			case *ast.StringLiteral:
				if v.Value == "" {
					return nil
				}
			}
		}
		s, ok := expr.(*ast.StringLiteral)
		if !ok {
			return errors.New("expected an image URL string")
		}
		image, err := newPreviewImage(s.Value.String(), number)
		if err != nil {
			return err
		}
		images = append(images, image)
		return nil
	}

	if err := appendImage(options["cover"], 1, true); err != nil {
		return nil, fmt.Errorf("bookFlip.cover: %w", err)
	}
	for index, page := range pages.Value {
		number := len(images) + 1
		if number >= 999 {
			number++ // 999 is reserved for the back cover.
		}
		if err := appendImage(page, number, false); err != nil {
			return nil, fmt.Errorf("bookFlip.pages[%d]: %w", index, err)
		}
	}
	if err := appendImage(options["backCover"], 999, true); err != nil {
		return nil, fmt.Errorf("bookFlip.backCover: %w", err)
	}
	if len(images) == 0 {
		return nil, fmt.Errorf("%w: bookFlip contains no images", errPreviewFormat)
	}
	return images, nil
}
