package librarios

import (
	"embed"
	"fmt"
	"github.com/librarios/librarios-go/internal/pkg/filepathx"
	"goyave.dev/goyave/v5/config"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/librarios/librarios-go/internal/app/librarios/database/repository"
	"github.com/librarios/librarios-go/internal/app/librarios/service/book"
	"github.com/librarios/librarios-go/internal/app/librarios/service/user"
	"goyave.dev/goyave/v5/util/session"

	"github.com/librarios/librarios-go/internal/app/librarios/http/route"

	"goyave.dev/goyave/v5"
	"goyave.dev/goyave/v5/util/errors"
	"goyave.dev/goyave/v5/util/fsutil"
	// Import the appropriate GORM dialect for the database you're using.
	_ "goyave.dev/goyave/v5/database/dialect/postgres"
	// _ "goyave.dev/goyave/v5/database/dialect/sqlite"
	_ "github.com/librarios/librarios-go/internal/app/librarios/docs"
)

//go:embed docs
var docs embed.FS

//go:embed resources
var resources embed.FS

type embedFS struct {
	lang      fsutil.FS
	swaggerUI fsutil.FS
	docs      fsutil.Embed
}

func initFS() embedFS {
	docsFS := fsutil.NewEmbed(docs)
	resourcesFS := fsutil.NewEmbed(resources)

	subFS := func(rootFS fsutil.Embed, dir string) fsutil.FS {
		fs, err := rootFS.Sub(dir)
		if err != nil {
			log.Fatalf("cannot find directory: %s, %v", dir, err)
		}
		return fs
	}

	return embedFS{
		docs:      docsFS,
		lang:      subFS(resourcesFS, "resources/lang"),
		swaggerUI: subFS(resourcesFS, "resources/swagger-ui"),
	}
}

func getConfigFilePath(baseDirs ...string) string {
	for _, baseDir := range baseDirs {
		env := strings.ToLower(os.Getenv("GOYAVE_ENV"))
		if env == "local" || env == "localhost" || env == "" {
			cfgPath := filepath.Join(baseDir, "config.json")
			if filepathx.Exists(cfgPath) {
				return cfgPath
			}
		}
		cfgPath := filepath.Join(baseDir, "config."+env+".json")
		if filepathx.Exists(cfgPath) {
			return cfgPath
		}
	}
	return ""
}

func loadConfig() (*config.Config, error) {
	cfgPath := getConfigFilePath("configs/librarios", "configs", "")
	if cfgPath == "" {
		return nil, errors.New("config file not found")
	}

	return config.LoadFrom(cfgPath)
}

func Main() {
	fs := initFS()

	cfg, err := loadConfig()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.(*errors.Error).String())
		os.Exit(1)
	}

	opts := goyave.Options{
		LangFS: fs.lang,
		Config: cfg,
	}

	server, err := goyave.New(opts)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.(*errors.Error).String())
		os.Exit(1)
	}

	logger := server.Logger
	logger.Info("Registering hooks")
	server.RegisterSignalHook()

	server.RegisterStartupHook(func(s *goyave.Server) {
		logger.Info("Server is listening", "host", s.Host())
	})

	server.RegisterShutdownHook(func(s *goyave.Server) {
		logger.Info("Server is shutting down")
	})

	registerServices(server)

	logger.Info("Registering routes")
	server.RegisterRoutes(func(server *goyave.Server, router *goyave.Router) {
		route.Register(router)

		router.Get("/swagger/doc.json", func(res *goyave.Response, req *goyave.Request) {
			res.File(fs.docs, "docs/swagger.json")
		})
		router.Static(fs.swaggerUI, "/swagger", false)
	})

	if err := server.Start(); err != nil {
		logger.Error(err)
		os.Exit(3)
	}
}

func registerServices(server *goyave.Server) {
	logger := server.Logger
	logger.Info("Registering services")

	db := server.DB()
	sess := session.GORM(db, nil)

	authorRepo := repository.NewAuthor(db)
	bookRepo := repository.NewBook(db)
	userRepo := repository.NewUser(db)

	server.RegisterService(book.NewService(sess, logger, authorRepo, bookRepo))
	server.RegisterService(user.NewService(sess, logger, userRepo))
}
