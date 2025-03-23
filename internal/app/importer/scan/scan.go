package scan

import (
	"bufio"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/librarios/librarios-go/internal/pkg/filepathx"
)

type Book struct {
	ISBN13     string `json:"isbn13,omitempty"`
	ISBN10     string `json:"isbn10,omitempty"`
	Title      string `json:"title,omitempty"`
	PubDate    string `json:"pubDate,omitempty"`
	RevPubDate string `json:"revPubDate,omitempty"`
	Price      string `json:"price,omitempty"`
}

type Buy struct {
	Date  string `json:"date,omitempty"`
	Price string `json:"price,omitempty"`
}

type Scan struct {
	Files []string `json:"files,omitempty"`
	Date  string   `json:"date,omitempty"`
	Pages int16    `json:"pages,omitempty"`
}

type ScanInfo struct {
	Book       *Book `json:"book,omitempty"`
	Buy        *Buy  `json:"buy,omitempty"`
	OriginBook *Book `json:"originBook,omitempty"`
	Scan       *Scan `json:"scan,omitempty"`
}

func (sb *ScanInfo) ensureBuyCreated() *Buy {
	if sb.Buy == nil {
		sb.Buy = &Buy{}
	}
	return sb.Buy
}

func (sb *ScanInfo) ensureOriginBookCreated() *Book {
	if sb.OriginBook == nil {
		sb.OriginBook = &Book{}
	}
	return sb.OriginBook
}

func (sb *ScanInfo) ensureScanCreated() *Scan {
	if sb.Scan == nil {
		sb.Scan = &Scan{}
	}
	return sb.Scan
}

func (sb *ScanInfo) setOriginBookTitle(title string) {
	if len(title) > 0 {
		sb.ensureOriginBookCreated().Title = title
	}
}

func (sb *ScanInfo) setOriginBookPubDate(pubDate string) {
	if len(pubDate) > 0 {
		sb.ensureOriginBookCreated().PubDate = pubDate
	}
}

func (sb *ScanInfo) setISBN(isbn string) bool {
	switch len(isbn) {
	case 13:
		sb.Book.ISBN13 = isbn
		return true
	case 10:
		sb.Book.ISBN10 = isbn
		return true
	default:
		return false
	}
}

func (sb *ScanInfo) setScanDate(scanDate string) {
	if len(scanDate) > 0 {
		sb.ensureScanCreated().Date = scanDate
	}
}

func (sb *ScanInfo) setScanPages(pages int16) {
	sb.ensureScanCreated().Pages = pages
}

func (sb *ScanInfo) setScanFiles(files []string) {
	sb.ensureScanCreated().Files = files
}

func readScanInfoFromFile(ctx context.Context, filename string) (*ScanInfo, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = file.Close()
	}()

	scanner := bufio.NewScanner(file)
	return readScanInfo(context.WithValue(ctx, "filename", filename), scanner)
}

func readScanInfoFromText(text string) (*ScanInfo, error) {
	reader := strings.NewReader(text)
	scanner := bufio.NewScanner(reader)
	return readScanInfo(context.Background(), scanner)
}

func readScanInfo(ctx context.Context, scanner *bufio.Scanner) (*ScanInfo, error) {
	scanBook := &ScanInfo{
		Scan:       nil,
		Book:       &Book{},
		OriginBook: nil,
	}

	for scanner.Scan() {
		line := scanner.Text()

		tokens := strings.SplitN(line, "=", 2)
		key := strings.TrimSpace(tokens[0])
		value := ""
		if len(tokens) >= 2 {
			value = strings.TrimSpace(tokens[1])
		}

		switch key {
		case "origPubDate":
			scanBook.setOriginBookPubDate(value)
		case "origTitle":
			scanBook.setOriginBookTitle(value)
		case "scanDate":
			scanBook.setScanDate(value)
		case "scanPages":
			if pages, err := strconv.ParseInt(value, 10, 16); err == nil {
				scanBook.setScanPages(int16(pages))
			}
		case "isbn":
			if !scanBook.setISBN(value) {
				slog.Warn("Invalid isbn number", "isbn", value, "filename", ctx.Value("filename"))
			}
		case "pubDate":
			scanBook.Book.PubDate = value
		case "revPubDate":
			scanBook.Book.RevPubDate = value
		case "price":
			scanBook.Book.Price = value
		case "owner":
		case "boughtDate":
			scanBook.ensureBuyCreated().Date = value
		case "boughtPrice":
			scanBook.ensureBuyCreated().Price = value
		default:
			slog.Warn("unhandled key", "key", key, "filename", ctx.Value("filename"))
		}
	}
	return scanBook, nil
}

// isScanInfoFile 은 주어진 파일이 스캔 정보를 담고 있는 텍스트 파일인지 확인합니다.
func isScanInfoFile(filename string) bool {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	return strings.ToLower(ext) == ".txt" && base != ext
}

// findScanFiles 은 주어진 디렉토리에 있는 pdf, zip 형식의 북스캔 파일을 찾아서 파일경로를 반환합니다.
func findScanFiles(dir string, scanInfoFilename string) []string {
	dirBasename := filepath.Base(dir)
	scanFileSet := mapset.NewSet[string]()

	candidateSet := mapset.NewSet[string]()
	candidateSet.Append(
		filepathx.ReplaceExt(scanInfoFilename, ".zip"),
		filepathx.ReplaceExt(scanInfoFilename, ".pdf"),
		filepath.Join(dir, dirBasename+".zip"),
		filepath.Join(dir, dirBasename+".pdf"),
	)
	for _, candidate := range candidateSet.ToSlice() {
		if filepathx.Exists(candidate) {
			scanFileSet.Add(candidate)
		}
	}

	// dir, scanInfoFilename 으로 시작하는 파일이 있는지 검색
	if entries, err := os.ReadDir(dir); err == nil {
		for _, entry := range entries {
			filename := entry.Name()
			if filename != dirBasename && strings.HasPrefix(filename, dirBasename) {
				ext := strings.ToLower(filepath.Ext(filename))
				if ext == ".zip" || ext == ".pdf" {
					scanFileSet.Add(filepath.Join(dir, filename))
				}
			}
		}
	}

	return scanFileSet.ToSlice()
}

// ProcessDir 함수는 주어진 디렉토리와 하위 디렉토리에서 스캔 정보 파일들을 찾아 반환합니다.
func ProcessDir(ctx context.Context, dir string) ([]*ScanInfo, error) {
	valueCtx := ctx

	var baseDir string
	if ctx.Value("baseDir") == nil {
		valueCtx = context.WithValue(ctx, "baseDir", dir)
		baseDir = dir
	} else {
		baseDir = ctx.Value("baseDir").(string)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var scanInfoList []*ScanInfo
	for _, entry := range entries {
		filename := filepath.Join(dir, entry.Name())

		// 서브 디렉토리 검색
		if entry.IsDir() {
			list, err := ProcessDir(valueCtx, filename)
			if err != nil {
				return nil, err
			}
			scanInfoList = append(scanInfoList, list...)
			continue
		}

		// 스캔 정보 파일이 아닌 경우 스킵
		if !isScanInfoFile(filename) {
			continue
		}

		// 스캔 정보 파일 확인
		slog.Debug("reading scan info", "filename", filename)
		scanInfo, err := readScanInfoFromFile(valueCtx, filename)
		if err != nil {
			return nil, err
		}

		// 현재 디렉토리에서 스캔 정보 파일과 매칭되는 파일들을 찾아서 스캔 정보에 추가
		if scanFiles := findScanFiles(dir, filename); len(scanFiles) > 0 {
			var relPaths []string
			for _, scanFile := range scanFiles {
				if relPath, err := filepath.Rel(baseDir, scanFile); err != nil {
					relPaths = append(relPaths, scanFile)
				} else {
					relPaths = append(relPaths, relPath)
				}
			}
			if len(relPaths) > 1 {
				slog.Info("multiple files", "files", relPaths)
			}

			scanInfo.setScanFiles(relPaths)
		} else {
			slog.Warn("cannot find scan files", "filename", filename)
		}

		scanInfoList = append(scanInfoList, scanInfo)
	}
	return scanInfoList, nil
}
