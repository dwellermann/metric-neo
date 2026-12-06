package main

import (
	"context"
	"encoding/json"
	"fmt"
	"metric-neo/internal/application"
	"metric-neo/internal/domain/entities"
	"metric-neo/internal/infrastructure/chrono"
	"os"
	"sync"

	wails "github.com/wailsapp/wails/v3/pkg/application"
)

// App ist der Wails-v3-Service (v2: App struct mit ctx + Bind).
// v3: plain Go struct mit expliziter App-Referenz (Dependency Injection),
// Lifecycle über ServiceStartup/ServiceShutdown.
type App struct {
	ctx           context.Context
	app           *wails.App
	configService *application.ConfigService
	// Services werden erst initialisiert nach Setup
	profileService    *application.ProfileService
	projectileService *application.ProjectileService
	sessionService    *application.SessionService
	sightService      *application.SightService
	opticService      *application.OpticService
	reticleService    *application.ReticleService
	ballisticsService *application.BallisticsService

	chronoService      chrono.ChronoService
	chronoVelocityChan chan float32
	chronoErrorChan    chan error
	chronoAutoRunning  bool
	chronoMu           sync.Mutex
}

// NewApp erstellt den App-Service. v3: bekommt die Application per DI übergeben.
func NewApp(app *wails.App) *App {
	return &App{app: app}
}

// ServiceStartup ist der v3-Lifecycle-Hook (v2: startup(ctx) via OnStartup).
// Wird vor app.Run() aufgerufen; Fehler terminieren den Start.
func (a *App) ServiceStartup(ctx context.Context, options wails.ServiceOptions) error {
	a.ctx = ctx

	// Initialisiere ConfigService
	configService, err := application.NewConfigService()
	if err != nil {
		a.app.Logger.Error("Failed to initialize config service", "error", err.Error())
		return err
	}
	a.configService = configService

	// Prüfe ob Setup benötigt wird
	if configService.NeedsSetup() {
		a.app.Logger.Info("First start detected - setup required")
		// Frontend zeigt Setup-Dialog
		// User wählt Verzeichnis über SelectDirectory()
		return nil
	}

	// Setup bereits abgeschlossen - initialisiere Services
	if err := a.initializeServices(); err != nil {
		a.app.Logger.Error("Failed to initialize services", "error", err.Error())
		return err
	}
	return nil
}

// ServiceShutdown räumt auf (v2: OnShutdown) — z. B. Chrono-Verbindung trennen.
func (a *App) ServiceShutdown() error {
	a.stopChrono()
	return nil
}

// initializeServices erstellt alle Services mit Config
//
// Go-Pattern: Factory Method
// Wird nach Setup oder beim Start (wenn Setup bereits erfolgt) aufgerufen
func (a *App) initializeServices() error {
	cfg := a.configService.GetConfig()
	dataDir := cfg.DataDir

	a.app.Logger.Info("Initializing services with data directory", "dir", dataDir)

	// Erstelle Services
	a.profileService = application.NewProfileService(dataDir)
	a.projectileService = application.NewProjectileService(dataDir)
	a.sessionService = application.NewSessionService(dataDir)
	a.sightService = application.NewSightService(dataDir)
	a.opticService = application.NewOpticService(dataDir)
	a.reticleService = application.NewReticleService(dataDir)
	a.ballisticsService = application.NewBallisticsService(a.projectileService, a.sessionService, a.profileService, a.opticService, a.reticleService)

	// ADR 005: Legacy-Sights → OpticProfiles migrieren + Default-Reticle anlegen (idempotent)
	if res := a.opticService.MigrateSightsToOptics(dataDir); !res.Success {
		a.app.Logger.Warn("Sights→Optics migration failed", "error", res.Error)
	}
	if err := a.reticleService.EnsureDefaultReticle(); err != nil {
		a.app.Logger.Warn("Default reticle failed", "error", err.Error())
	}

	if a.chronoService == nil {
		a.chronoService = chrono.NewSerialChrono()
	}

	return nil
}

// --- Setup-Flow für Frontend ---

// NeedsSetup prüft ob Initial-Setup benötigt wird
//
// Frontend kann dies beim Start aufrufen um Setup-Dialog zu zeigen
func (a *App) NeedsSetup() bool {
	return a.configService.NeedsSetup()
}

// GetSuggestedDataDir gibt Vorschlag für Daten-Verzeichnis zurück
//
// Frontend kann dies als Default im Verzeichnis-Auswahl-Dialog nutzen
func (a *App) GetSuggestedDataDir() string {
	dir, err := a.configService.GetSuggestedDataDir()
	if err != nil {
		return ""
	}
	return dir
}

// SelectDataDirectory öffnet Verzeichnis-Auswahl-Dialog
//
// v3: app.Dialog.OpenFile() mit Directory-Optionen (v2: runtime.OpenDirectoryDialog)
// Gibt nur das gewählte Verzeichnis zurück, initialisiert NICHT
// Frontend zeigt Verzeichnis an, User bestätigt mit "Start"
func (a *App) SelectDataDirectory() application.Result[string] {
	// Starte im Home-Verzeichnis (existiert immer auf Linux/Mac/Windows)
	// User kann dort neuen Ordner erstellen
	homeDir, err := os.UserHomeDir()
	if err != nil {
		a.app.Logger.Error("Failed to get home directory", "error", err.Error())
		return application.Fail[string](err)
	}

	a.app.Logger.Debug("Opening directory dialog", "dir", homeDir)

	// Öffne Directory-Dialog (v3: chainable Dialog-API)
	selectedDir, err := a.app.Dialog.OpenFile().
		SetTitle("Wähle Verzeichnis für Metric Neo Daten").
		SetDirectory(homeDir).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()

	if err != nil {
		a.app.Logger.Error("OpenFile dialog failed", "error", err.Error())
		return application.Fail[string](err)
	}

	// User hat abgebrochen
	if selectedDir == "" {
		a.app.Logger.Info("User cancelled directory selection")
		return application.FailWithMessage[string]("Kein Verzeichnis gewählt")
	}

	a.app.Logger.Info("User selected directory", "dir", selectedDir)
	return application.OK(selectedDir)
}

// CompleteSetup führt Setup mit gewähltem Verzeichnis durch
//
// Erstellt Config, initialisiert Repository-Verzeichnisse, startet Services
// Wird aufgerufen wenn User auf "Start" klickt nach Verzeichnis-Auswahl
func (a *App) CompleteSetup(dataDir string) application.Result[bool] {
	a.app.Logger.Info("Completing setup with directory", "dir", dataDir)

	// Führe Setup durch
	if err := a.configService.CompleteSetup(dataDir); err != nil {
		a.app.Logger.Error("Setup failed", "error", err.Error())
		return application.Fail[bool](err)
	}

	// Initialisiere Services
	if err := a.initializeServices(); err != nil {
		a.app.Logger.Error("Service initialization failed", "error", err.Error())
		return application.Fail[bool](err)
	}

	a.app.Logger.Info("Setup completed successfully")
	return application.OK(true)
}

// GetCurrentDataDir gibt aktuelles Daten-Verzeichnis zurück
func (a *App) GetCurrentDataDir() string {
	if a.configService.NeedsSetup() {
		return ""
	}
	return a.configService.GetDataDir()
}

// GetChronoConfig gibt die aktuelle Chrono-Konfiguration zurück
func (a *App) GetChronoConfig() application.Result[application.ChronoConfigDTO] {
	if a.configService == nil || a.configService.NeedsSetup() {
		return application.FailWithMessage[application.ChronoConfigDTO]("Config not initialized - setup not completed")
	}
	return application.OK(a.configService.GetChronoConfig())
}

// UpdateChronoConfig speichert Chrono-Konfiguration
func (a *App) UpdateChronoConfig(enabled bool, port string, baudRate int, autoRecord bool) application.Result[application.ChronoConfigDTO] {
	if a.configService == nil || a.configService.NeedsSetup() {
		return application.FailWithMessage[application.ChronoConfigDTO]("Config not initialized - setup not completed")
	}

	cfg := application.ChronoConfigDTO{
		Enabled:    enabled,
		Port:       port,
		BaudRate:   baudRate,
		AutoRecord: autoRecord,
	}

	if err := a.configService.UpdateChronoConfig(cfg); err != nil {
		return application.Fail[application.ChronoConfigDTO](err)
	}

	if !enabled || port == "" || baudRate <= 0 {
		a.stopChrono()
	}

	return application.OK(a.configService.GetChronoConfig())
}

// SessionPollChrono prüft, ob neue Chrono-Messwerte verfügbar sind und zeichnet sie automatisch auf.
// Option A: Frontend pollt diese Methode regelmäßig.
func (a *App) SessionPollChrono(sessionID string) application.Result[application.ChronoPollResultDTO] {
	if a.configService == nil || a.configService.NeedsSetup() {
		return application.FailWithMessage[application.ChronoPollResultDTO]("Config not initialized - setup not completed")
	}
	if a.sessionService == nil {
		return application.FailWithMessage[application.ChronoPollResultDTO]("Services not initialized - setup not completed")
	}
	if sessionID == "" {
		return application.FailWithMessage[application.ChronoPollResultDTO]("Session-ID darf nicht leer sein")
	}

	cfg := a.configService.GetConfig()
	if !cfg.ChronoEnabled || !cfg.ChronoAutoRecord {
		return application.OK(application.ChronoPollResultDTO{Recorded: false})
	}
	if cfg.ChronoPort == "" || cfg.ChronoBaudRate <= 0 {
		return application.FailWithMessage[application.ChronoPollResultDTO]("Chrono ist nicht korrekt konfiguriert")
	}

	if err := a.ensureChronoRunning(cfg.ChronoPort, cfg.ChronoBaudRate); err != nil {
		return application.Fail[application.ChronoPollResultDTO](err)
	}

	select {
	case err := <-a.chronoErrorChan:
		return application.Fail[application.ChronoPollResultDTO](err)
	case velocity := <-a.chronoVelocityChan:
		recordResult := a.sessionService.RecordShot(sessionID, float64(velocity))
		if !recordResult.Success {
			return application.FailWithMessage[application.ChronoPollResultDTO](recordResult.Error)
		}
		v := float64(velocity)
		dto := application.ChronoPollResultDTO{
			Recorded:    true,
			VelocityMPS: &v,
			Session:     &recordResult.Data,
		}
		return application.OK(dto)
	default:
		return application.OK(application.ChronoPollResultDTO{Recorded: false})
	}
}

func (a *App) ensureChronoRunning(port string, baudRate int) error {
	a.chronoMu.Lock()
	defer a.chronoMu.Unlock()

	if a.chronoService == nil {
		a.chronoService = chrono.NewSerialChrono()
	}

	if !a.chronoService.IsConnected() {
		if err := a.chronoService.Connect(port, baudRate); err != nil {
			return err
		}
	}

	if a.chronoVelocityChan == nil {
		a.chronoVelocityChan = make(chan float32, 16)
	}
	if a.chronoErrorChan == nil {
		a.chronoErrorChan = make(chan error, 8)
	}

	if !a.chronoAutoRunning {
		a.chronoService.StartAutoRead(a.chronoVelocityChan, a.chronoErrorChan)
		a.chronoAutoRunning = true
	}

	return nil
}

func (a *App) stopChrono() {
	a.chronoMu.Lock()
	defer a.chronoMu.Unlock()

	if a.chronoService != nil && a.chronoAutoRunning {
		a.chronoService.StopAutoRead()
		a.chronoAutoRunning = false
	}

	if a.chronoService != nil && a.chronoService.IsConnected() {
		_ = a.chronoService.Disconnect()
	}
}

// GetSystemTheme gibt das System-Theme zurück (dark/light)
//
// Detektiert automatisch basierend auf OS:
// - Linux: gsettings (GNOME)
// - Windows: Registry
// - macOS: defaults
func (a *App) GetSystemTheme() string {
	return application.GetSystemTheme()
}

// ChangeDataDirectory ändert das Daten-Verzeichnis
//
// WARNUNG: Verschiebt NICHT automatisch die Daten!
// Frontend muss vorher fragen ob Daten kopiert werden sollen
func (a *App) ChangeDataDirectory() application.Result[string] {
	currentDir := a.configService.GetDataDir()

	// v3: chainable Dialog-API (v2: runtime.OpenDirectoryDialog)
	selectedDir, err := a.app.Dialog.OpenFile().
		SetTitle("Neues Daten-Verzeichnis wählen").
		SetDirectory(currentDir).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()

	if err != nil {
		return application.Fail[string](err)
	}

	if selectedDir == "" {
		return application.FailWithMessage[string]("Kein Verzeichnis gewählt")
	}

	if err := a.configService.ChangeDataDir(selectedDir); err != nil {
		return application.Fail[string](err)
	}

	// Services neu initialisieren mit neuem Verzeichnis
	if err := a.initializeServices(); err != nil {
		return application.Fail[string](err)
	}

	return application.OK(selectedDir)
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetAppInfo liefert Metadaten fürs Über-Dialog und Frontend.
func (a *App) GetAppInfo() map[string]string {
	return map[string]string{
		"name":    "Metric Neo",
		"version": AppVersion,
		"license": "GPL-3.0",
		"repo":    "https://github.com/dwellermann/metric-neo",
		"author":  "Daniel Wellermann",
	}
}

// ShowAbout öffnet den nativen Über-Dialog (Menü Hilfe → Über), lokalisiert nach currentLocale.
// v3-API: app.Dialog.Info() liefert *MessageDialog (chainable: SetTitle/SetMessage/Show).
func (a *App) ShowAbout() {
	title := "Über Metric Neo"
	msg := "Metric Neo " + AppVersion + "\n\n" +
		"Offline-first Plattform für ballistische Messdaten (LMBR-Chronograph via RS232),\n" +
		"Inventar-Verwaltung und JSON-Audit-Trail.\n\n" +
		"Autor: Daniel Wellermann\nLizenz: GPL-3.0\nhttps://github.com/dwellermann/metric-neo"
	if currentLocale == "en" {
		title = "About Metric Neo"
		msg = "Metric Neo " + AppVersion + "\n\n" +
			"Offline-first platform for ballistic measurement data (LMBR chronograph via RS232),\n" +
			"inventory management and JSON audit trail.\n\n" +
			"Author: Daniel Wellermann\nLicense: GPL-3.0\nhttps://github.com/dwellermann/metric-neo"
	}
	a.app.Dialog.Info().
		SetTitle(title).
		SetMessage(msg).
		Show()
}

// ==================== PROFILE SERVICE DELEGATION ====================

// ProfileCreateProfile erstellt ein neues Profil
func (a *App) ProfileCreateProfile(name string, category string, barrelLengthMM float64, triggerWeightG float64, sightHeightMM float64) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.CreateProfile(name, category, barrelLengthMM, triggerWeightG, sightHeightMM)
}

// ProfileLoadProfile lädt ein Profil nach ID
func (a *App) ProfileLoadProfile(id string) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.LoadProfile(id)
}

// ProfileListProfiles listet alle Profile auf
func (a *App) ProfileListProfiles() application.Result[[]application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[[]application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.ListProfiles()
}

// ProfileUpdateProfile aktualisiert die Basisdaten eines Profils
func (a *App) ProfileUpdateProfile(
	profileID string,
	name string,
	category string,
	barrelLengthMM float64,
	triggerWeightG float64,
	sightHeightMM float64,
) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.UpdateProfile(profileID, name, category, barrelLengthMM, triggerWeightG, sightHeightMM)
}

// ProfileDeleteProfile löscht ein Profil
func (a *App) ProfileDeleteProfile(id string) application.Result[bool] {
	if a.profileService == nil {
		return application.FailWithMessage[bool]("Services not initialized - setup not completed")
	}
	return a.profileService.DeleteProfile(id)
}

// ProfileSetOptic setzt eine Optik für ein Profil
func (a *App) ProfileSetOptic(profileID string, opticType string, modelName string, weightG float64, minMagnification float64, maxMagnification float64) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.SetOptic(profileID, opticType, modelName, weightG, minMagnification, maxMagnification)
}

// ProfileRemoveOptic entfernt die Optik von einem Profil
func (a *App) ProfileRemoveOptic(profileID string) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.RemoveOptic(profileID)
}

// ProfileLinkOpticByID verknüpft eine bestehende Optik mit einem Profil
func (a *App) ProfileLinkOpticByID(profileID string, sightID string) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.LinkOpticByID(profileID, sightID)
}

// ProfileUpdateTwistRate aktualisiert die Drallrate eines Profils
func (a *App) ProfileSetTwistRate(profileID string, twistRateMM float64) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.SetTwistRate(profileID, twistRateMM)
}

// ProfileRemoveTwistRate entfernt den Drall eines Profils
func (a *App) ProfileRemoveTwistRate(profileID string) application.Result[application.ProfileDTO] {
	if a.profileService == nil {
		return application.FailWithMessage[application.ProfileDTO]("Services not initialized - setup not completed")
	}
	return a.profileService.RemoveTwistRate(profileID)
}

// SightCreateSight erstellt eine neue Optik
func (a *App) SightCreateSight(typeName string, modelName string, weightG float64, minMagnification float64, maxMagnification float64) application.Result[application.SightDTO] {
	if a.sightService == nil {
		return application.FailWithMessage[application.SightDTO]("Services not initialized - setup not completed")
	}
	return a.sightService.CreateSight(typeName, modelName, weightG, minMagnification, maxMagnification)
}

// SightLoadSight lädt eine Optik
func (a *App) SightLoadSight(id string) application.Result[application.SightDTO] {
	if a.sightService == nil {
		return application.FailWithMessage[application.SightDTO]("Services not initialized - setup not completed")
	}
	return a.sightService.LoadSight(id)
}

// SightListSights listet alle Optiken auf
func (a *App) SightListSights() application.Result[[]application.SightDTO] {
	if a.sightService == nil {
		return application.FailWithMessage[[]application.SightDTO]("Services not initialized - setup not completed")
	}
	return a.sightService.ListSights()
}

// SightUpdateSight aktualisiert eine Optik
func (a *App) SightUpdateSight(id string, typeName string, modelName string, weightG float64, minMagnification float64, maxMagnification float64) application.Result[application.SightDTO] {
	if a.sightService == nil {
		return application.FailWithMessage[application.SightDTO]("Services not initialized - setup not completed")
	}
	return a.sightService.UpdateSight(id, typeName, modelName, weightG, minMagnification, maxMagnification)
}

// SightDeleteSight löscht eine Optik
func (a *App) SightDeleteSight(id string) application.Result[bool] {
	if a.sightService == nil {
		return application.FailWithMessage[bool]("Services not initialized - setup not completed")
	}
	return a.sightService.DeleteSight(id)
}

// ==================== PROJECTILE SERVICE DELEGATION ====================

// ProjectileCreateProjectile erstellt ein neues Projektil/Munitionstyp
func (a *App) ProjectileCreateProjectile(name string, weightGrams float64, bc float64, diameterMM float64, bcDragModel string) application.Result[application.ProjectileDTO] {
	if a.projectileService == nil {
		return application.FailWithMessage[application.ProjectileDTO]("Services not initialized - setup not completed")
	}
	return a.projectileService.CreateProjectile(name, weightGrams, bc, diameterMM, bcDragModel)
}

// ProjectileLoadProjectile lädt ein Projektil nach ID
func (a *App) ProjectileLoadProjectile(id string) application.Result[application.ProjectileDTO] {
	if a.projectileService == nil {
		return application.FailWithMessage[application.ProjectileDTO]("Services not initialized - setup not completed")
	}
	return a.projectileService.LoadProjectile(id)
}

// ProjectileListProjectiles listet alle Projektile auf
func (a *App) ProjectileListProjectiles() application.Result[[]application.ProjectileDTO] {
	if a.projectileService == nil {
		return application.FailWithMessage[[]application.ProjectileDTO]("Services not initialized - setup not completed")
	}
	return a.projectileService.ListProjectiles()
}

// ProjectileDeleteProjectile löscht ein Projektil
func (a *App) ProjectileDeleteProjectile(id string) application.Result[bool] {
	if a.projectileService == nil {
		return application.FailWithMessage[bool]("Services not initialized - setup not completed")
	}
	return a.projectileService.DeleteProjectile(id)
}

// ProjectileUpdateBC aktualisiert den BC-Wert eines Projektils
func (a *App) ProjectileUpdateBC(projectileID string, newBC float64) application.Result[application.ProjectileDTO] {
	if a.projectileService == nil {
		return application.FailWithMessage[application.ProjectileDTO]("Services not initialized - setup not completed")
	}
	return a.projectileService.UpdateBC(projectileID, newBC)
}

// ProjectileUpdateProjectile aktualisiert die Basisdaten eines Projektils
func (a *App) ProjectileUpdateProjectile(projectileID string, name string, weightGrams float64, bc float64, diameterMM float64, bcDragModel string) application.Result[application.ProjectileDTO] {
	if a.projectileService == nil {
		return application.FailWithMessage[application.ProjectileDTO]("Services not initialized - setup not completed")
	}
	return a.projectileService.UpdateProjectile(projectileID, name, weightGrams, bc, diameterMM, bcDragModel)
}

// ==================== SESSION SERVICE DELEGATION ====================

// SessionCreateSession erstellt eine neue Session
func (a *App) SessionCreateSession(profileID string, projectileID string, temperatureCelsius *float64, note string) application.Result[application.SessionDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[application.SessionDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.CreateSession(profileID, projectileID, temperatureCelsius, note)
}

// SessionRecordShot zeichnet einen neuen Schuss in einer Session auf
func (a *App) SessionRecordShot(sessionID string, velocityMPS float64) application.Result[application.SessionDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[application.SessionDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.RecordShot(sessionID, velocityMPS)
}

// SessionMarkShotInvalid markiert einen Schuss als ungültig
func (a *App) SessionMarkShotInvalid(sessionID string, shotIndex int) application.Result[application.SessionDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[application.SessionDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.MarkShotInvalid(sessionID, shotIndex)
}

// SessionGetStatistics gibt die Statistiken einer Session zurück
func (a *App) SessionGetStatistics(sessionID string) application.Result[application.StatisticsDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[application.StatisticsDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.GetStatistics(sessionID)
}

// SessionLoadSession lädt eine komplette Session mit allen Schüssen
func (a *App) SessionLoadSession(id string) application.Result[application.SessionDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[application.SessionDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.LoadSession(id)
}

// SessionListSessions listet alle Sessions auf (Metadaten ohne Schüsse)
func (a *App) SessionListSessions() application.Result[[]application.SessionMetaDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[[]application.SessionMetaDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.ListSessions()
}

// SessionDeleteSession löscht eine Session
func (a *App) SessionDeleteSession(id string) application.Result[bool] {
	if a.sessionService == nil {
		return application.FailWithMessage[bool]("Services not initialized - setup not completed")
	}
	return a.sessionService.DeleteSession(id)
}

// SessionUpdateNote aktualisiert die Notiz einer Session
func (a *App) SessionUpdateNote(sessionID string, note string) application.Result[application.SessionDTO] {
	if a.sessionService == nil {
		return application.FailWithMessage[application.SessionDTO]("Services not initialized - setup not completed")
	}
	return a.sessionService.UpdateNote(sessionID, note)
}

// ==================== OPTIC PROFILE (ADR 005) ====================

func (a *App) OpticCreateOptic(modelName string, typ string, weightG float64, clickValue float64, clickUnit string, focalPlane string, minZoom float64, maxZoom float64, referenceZoom float64, totalElevationMRAD float64, totalWindageMRAD float64, heightOverBoreMM float64) application.Result[application.OpticProfileDTO] {
	if a.opticService == nil {
		return application.FailWithMessage[application.OpticProfileDTO]("Services not initialized - setup not completed")
	}
	return a.opticService.CreateOptic(application.OpticProfileDTO{
		ModelName: modelName, Type: typ, WeightG: weightG,
		ClickValue: clickValue, ClickUnit: clickUnit, FocalPlane: focalPlane,
		MinZoom: minZoom, MaxZoom: maxZoom, ReferenceZoom: referenceZoom,
		TotalElevationTravelMRAD: totalElevationMRAD, TotalWindageTravelMRAD: totalWindageMRAD,
		HeightOverBoreMM: heightOverBoreMM,
	})
}

func (a *App) OpticListOptics() application.Result[[]application.OpticProfileDTO] {
	if a.opticService == nil {
		return application.FailWithMessage[[]application.OpticProfileDTO]("Services not initialized - setup not completed")
	}
	return a.opticService.ListOptics()
}

func (a *App) OpticUpdateOptic(d application.OpticProfileDTO) application.Result[application.OpticProfileDTO] {
	if a.opticService == nil {
		return application.FailWithMessage[application.OpticProfileDTO]("Services not initialized - setup not completed")
	}
	return a.opticService.UpdateOptic(d)
}

func (a *App) OpticDeleteOptic(id string) application.Result[bool] {
	if a.opticService == nil {
		return application.FailWithMessage[bool]("Services not initialized - setup not completed")
	}
	return a.opticService.DeleteOptic(id)
}

// ==================== RETICLE (ADR 005) ====================

func (a *App) ReticleListReticles() application.Result[[]application.ReticleDTO] {
	if a.reticleService == nil {
		return application.FailWithMessage[[]application.ReticleDTO]("Services not initialized - setup not completed")
	}
	return a.reticleService.ListReticles()
}

func (a *App) ReticleCreateReticle(name string, unit string, primitivesJSON string) application.Result[application.ReticleDTO] {
	if a.reticleService == nil {
		return application.FailWithMessage[application.ReticleDTO]("Services not initialized - setup not completed")
	}
	var prims []entities.ReticlePrimitive
	if err := json.Unmarshal([]byte(primitivesJSON), &prims); err != nil {
		return application.FailWithMessage[application.ReticleDTO]("Primitives-JSON ungültig: " + err.Error())
	}
	return a.reticleService.CreateReticle(application.ReticleDTO{Name: name, Unit: unit, Primitives: prims})
}

func (a *App) ReticleUpdateReticle(id string, name string, unit string, primitivesJSON string) application.Result[application.ReticleDTO] {
	if a.reticleService == nil {
		return application.FailWithMessage[application.ReticleDTO]("Services not initialized - setup not completed")
	}
	var prims []entities.ReticlePrimitive
	if err := json.Unmarshal([]byte(primitivesJSON), &prims); err != nil {
		return application.FailWithMessage[application.ReticleDTO]("Primitives-JSON ungültig: " + err.Error())
	}
	return a.reticleService.UpdateReticle(application.ReticleDTO{ID: id, Name: name, Unit: unit, Primitives: prims})
}

func (a *App) ReticleDeleteReticle(id string) application.Result[bool] {
	if a.reticleService == nil {
		return application.FailWithMessage[bool]("Services not initialized - setup not completed")
	}
	return a.reticleService.DeleteReticle(id)
}

// ==================== BALLISTICS (ADR 004) ====================

func (a *App) BallisticsCalculate(in application.BallisticInputDTO) application.Result[application.BallisticResultDTO] {
	if a.ballisticsService == nil {
		return application.FailWithMessage[application.BallisticResultDTO]("Services not initialized - setup not completed")
	}
	return a.ballisticsService.Calculate(in)
}
