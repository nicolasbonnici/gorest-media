package media

import (
	"fmt"
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest-media/migrations"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/logger"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-media"

var (
	_ plugin.Plugin            = (*MediaPlugin)(nil)
	_ plugin.EndpointSetup     = (*MediaPlugin)(nil)
	_ plugin.ManifestProvider  = (*MediaPlugin)(nil)
	_ plugin.MigrationProvider = (*MediaPlugin)(nil)
	_ plugin.OpenAPIProvider   = (*MediaPlugin)(nil)
)

type MediaPlugin struct {
	config  Config
	db      database.Database
	storage Storage
	service *MediaService
}

func (p *MediaPlugin) GetService() *MediaService { return p.service }

func NewPlugin() plugin.Plugin {
	return &MediaPlugin{}
}

func (p *MediaPlugin) Name() string { return "media" }

func (p *MediaPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
		WriteRoutes: []plugin.Route{
			{Method: fiber.MethodPost, Path: "/media"},
			{Method: fiber.MethodPut, Path: "/media/:id"},
			{Method: fiber.MethodDelete, Path: "/media/:id"},
		},
	}
}

func (p *MediaPlugin) Initialize(raw map[string]any) error {
	cfg, env, err := plugin.DecodeConfig[Config](raw)
	if err != nil {
		return err
	}
	cfg.Database = env.DB
	cfg.AuthMiddleware = env.AuthMiddleware()
	p.config, p.db = *cfg, env.DB

	if p.db == nil {
		logger.Log.Warn("Media plugin initialized without database - endpoints will not be available")
		return nil
	}

	storage, err := NewStorage(&p.config)
	if err != nil {
		return fmt.Errorf("initialize media storage backend: %w", err)
	}
	p.storage = storage
	p.service = NewMediaService(p.db, &p.config, storage)
	return nil
}

func (p *MediaPlugin) SetupEndpoints(router fiber.Router) error {
	if p.service == nil {
		logger.Log.Warn("Media plugin service not initialized, skipping endpoint registration")
		return nil
	}

	RegisterRoutes(router, p.db, &p.config, p.service)
	logger.Log.Info("Media plugin endpoints registered")
	return nil
}

func (p *MediaPlugin) MigrationSource() any {
	return migrations.GetMigrations()
}

func (p *MediaPlugin) MigrationDependencies() []string { return []string{} }

func (p *MediaPlugin) GetOpenAPIResources() []plugin.OpenAPIResource {
	return []plugin.OpenAPIResource{
		{
			Name:          "media",
			PluralName:    "media",
			BasePath:      "/media",
			Tags:          []string{"Media"},
			ResponseModel: MediaResponseDTO{},
			UpdateModel:   MediaUpdateDTO{},
			Description:   "Files (images, video, documents, spreadsheets, and any other format) stored locally or on a CDN",
		},
	}
}
