// Route wiring: every /api/v1 endpoint with its middleware composition.
// Public: health, auth status/setup/register/login. Authenticated: the
// rest of /auth/*, the Phase 2 files/uploads/tags engines. Admin-only:
// /admin/* (RequireAuth → RequireAdmin).
package main

import (
	"net/http"

	"aetherdrive/internal/config"
	"aetherdrive/internal/db"
	"aetherdrive/internal/middleware"
	"aetherdrive/internal/modules/admin"
	"aetherdrive/internal/modules/auth"
	"aetherdrive/internal/modules/files"
	"aetherdrive/internal/modules/folders"
	"aetherdrive/internal/modules/health"
	"aetherdrive/internal/modules/notifications"
	"aetherdrive/internal/modules/shares"
	"aetherdrive/internal/modules/tags"
	"aetherdrive/internal/modules/uploads"
	"aetherdrive/internal/modules/versions"
	"aetherdrive/internal/modules/webdav"
	"aetherdrive/internal/pkg/apierr"
	"aetherdrive/internal/pkg/authctx"
	"aetherdrive/internal/pkg/response"
	"aetherdrive/web"
)

func buildMux(
	cfg config.Config,
	handle *db.Handle,
	authSvc *auth.Service,
	adminSvc *admin.Service,
	filesSvc *files.Service,
	foldersSvc *folders.Service,
	uploadsSvc *uploads.Service,
	tagsSvc *tags.Service,
	sharesSvc *shares.Service,
	versionsSvc *versions.Service,
	webdavH *webdav.Handler,
	authLimiter *middleware.RateLimiter,
	notifySvc *notifications.Service,
	storageProfile *config.Resolver,
	presence *auth.Presence,
) *http.ServeMux {
	mux := http.NewServeMux()

	// --- public -------------------------------------------------------------
	healthHandler := health.New(handle.Read, storageProfile)
	mux.Handle("GET /api/v1/health", healthHandler)

	authH := auth.NewHandler(authSvc)
	adminH := admin.NewHandler(adminSvc)

	mux.HandleFunc("GET /api/v1/auth/status", authH.Status)
	mux.HandleFunc("POST /api/v1/auth/setup", authH.Setup)
	mux.Handle("POST /api/v1/auth/register",
		authLimiter.Middleware(http.HandlerFunc(authH.Register)))
	mux.Handle("POST /api/v1/auth/login",
		authLimiter.Middleware(http.HandlerFunc(authH.Login)))
	// Phase 11C: public second-step 2FA verification (rate-limited).
	mux.Handle("POST /api/v1/auth/login/2fa",
		authLimiter.Middleware(http.HandlerFunc(authH.Login2FA)))
	// Phase 8C-2: dual-mode password recovery (public, rate-limited).
	mux.Handle("POST /api/v1/auth/forgot-password",
		authLimiter.Middleware(http.HandlerFunc(authH.ForgotPassword)))
	mux.Handle("POST /api/v1/auth/reset-password",
		authLimiter.Middleware(http.HandlerFunc(authH.ResetPassword)))
	mux.Handle("POST /api/v1/auth/forgot-password/request-admin",
		authLimiter.Middleware(http.HandlerFunc(authH.RequestAdminReset)))
	// Public custom branding logo (Login + future public share pages).
	mux.HandleFunc("GET /api/v1/branding/logo", adminH.GetLogo)

	// Phase 11C: PWA manifest + generated PNG icons + privacy-safe SW.
	mux.HandleFunc("GET /manifest.webmanifest", adminH.Manifest)
	mux.HandleFunc("GET /pwa-icon-192.png", adminH.PWAIcon(192))
	mux.HandleFunc("GET /pwa-icon-512.png", adminH.PWAIcon(512))
	mux.HandleFunc("GET /apple-touch-icon.png", adminH.PWAIcon(180))
	mux.HandleFunc("GET /sw.js", web.StaticAsset("sw.js", "application/javascript; charset=utf-8"))

	// --- authenticated --------------------------------------------------------
	// Phase 6A: every validated request also touches the live presence tracker
	// (in-memory instant; users.last_seen_at DB flush throttled to 60 s/user).
	requireAuth := middleware.RequireAuthWithPresence(authSvc,
		func(u *authctx.User, req *http.Request) {
			presence.Touch(u.ID, middleware.ClientIP(req), req.UserAgent())
		})
	authed := func(h http.Handler) http.Handler { return requireAuth(h) }

	mux.Handle("POST /api/v1/auth/logout", authed(http.HandlerFunc(authH.Logout)))
	mux.Handle("GET /api/v1/auth/me", authed(http.HandlerFunc(authH.Me)))
	mux.Handle("PATCH /api/v1/auth/password", authed(http.HandlerFunc(authH.ChangePassword)))
	mux.Handle("POST /api/v1/auth/recovery-code/generate", authed(http.HandlerFunc(authH.GenerateRecoveryCode)))
	// Phase 11C: TOTP 2FA management + revocable WebDAV app passwords.
	mux.Handle("POST /api/v1/auth/2fa/setup", authed(http.HandlerFunc(authH.Setup2FA)))
	mux.Handle("POST /api/v1/auth/2fa/enable", authed(http.HandlerFunc(authH.Enable2FA)))
	mux.Handle("POST /api/v1/auth/2fa/disable", authed(http.HandlerFunc(authH.Disable2FA)))
	mux.Handle("GET /api/v1/auth/app-passwords", authed(http.HandlerFunc(authH.ListAppPasswordsHandler)))
	mux.Handle("POST /api/v1/auth/app-passwords", authed(http.HandlerFunc(authH.CreateAppPasswordHandler)))
	mux.Handle("DELETE /api/v1/auth/app-passwords/{id}", authed(http.HandlerFunc(authH.DeleteAppPasswordHandler)))
	mux.Handle("PATCH /api/v1/auth/profile", authed(http.HandlerFunc(authH.UpdateProfile)))
	mux.Handle("GET /api/v1/auth/sessions", authed(http.HandlerFunc(authH.ListSessions)))
	mux.Handle("DELETE /api/v1/auth/sessions/{id}", authed(http.HandlerFunc(authH.RevokeSession)))
	// Phase 13: cached software-update status for every authenticated user.
	mux.Handle("GET /api/v1/system/update-status", authed(http.HandlerFunc(adminH.GetUpdateStatusHandler)))
	mux.Handle("GET /api/v1/auth/privacy", authed(http.HandlerFunc(authH.Privacy)))
	mux.Handle("POST /api/v1/auth/avatar", authed(http.HandlerFunc(authH.UploadAvatar)))
	mux.Handle("DELETE /api/v1/auth/avatar", authed(http.HandlerFunc(authH.DeleteAvatar)))
	mux.Handle("GET /api/v1/users/{id}/avatar", authed(http.HandlerFunc(authH.GetAvatar)))

	// --- Phase 2: files engine (all owner-scoped via authctx) -----------------
	filesH := files.NewHandler(filesSvc)
	foldersH := folders.NewHandler(foldersSvc)
	mux.Handle("POST /api/v1/folders/ensure-tree", authed(http.HandlerFunc(foldersH.EnsureTree)))
	mux.Handle("GET /api/v1/files", authed(http.HandlerFunc(filesH.List)))
	mux.Handle("GET /api/v1/files/tree", authed(http.HandlerFunc(filesH.Tree)))
	mux.Handle("POST /api/v1/files/folder", authed(http.HandlerFunc(filesH.CreateFolder)))
	mux.Handle("POST /api/v1/files/note", authed(http.HandlerFunc(filesH.CreateNote)))
	mux.Handle("POST /api/v1/files/copy", authed(http.HandlerFunc(filesH.Copy)))
	mux.Handle("POST /api/v1/files/bulk", authed(http.HandlerFunc(filesH.Bulk)))
	mux.Handle("POST /api/v1/files/bulk/download", authed(http.HandlerFunc(filesH.BulkDownload)))
	mux.Handle("POST /api/v1/files/bulk/trash", authed(http.HandlerFunc(filesH.BulkTrash)))
	mux.Handle("POST /api/v1/files/bulk/move", authed(http.HandlerFunc(filesH.BulkMove)))
	mux.Handle("POST /api/v1/files/bulk/star", authed(http.HandlerFunc(filesH.BulkStar)))
	mux.Handle("POST /api/v1/files/download-zip", authed(http.HandlerFunc(filesH.DownloadZIP)))
	mux.Handle("DELETE /api/v1/files/trash/empty", authed(http.HandlerFunc(filesH.EmptyTrash)))
	mux.Handle("PATCH /api/v1/files/{id}", authed(http.HandlerFunc(filesH.Patch)))
	mux.Handle("POST /api/v1/files/{id}/restore", authed(http.HandlerFunc(filesH.Restore)))
	mux.Handle("GET /api/v1/files/{id}/download", authed(http.HandlerFunc(filesH.Download)))
	mux.Handle("PUT /api/v1/files/{id}/thumb", authed(http.HandlerFunc(filesH.PutThumb)))
	mux.Handle("GET /api/v1/files/{id}/thumb", authed(http.HandlerFunc(filesH.GetThumb)))
	mux.Handle("POST /api/v1/files/{id}/stream-token", authed(http.HandlerFunc(filesH.StreamToken)))
	// Phase 9B: token-scoped unauthenticated media stream (zero-RAM, 206).
	mux.HandleFunc("GET /api/v1/media/stream/{token}/{filename}", filesH.PublicStream)
	mux.Handle("DELETE /api/v1/files/{id}", authed(http.HandlerFunc(filesH.Delete)))

	// --- Phase 5B: file versioning & instant restore --------------------------
	versionsH := versions.NewHandler(versionsSvc)
	mux.Handle("GET /api/v1/files/{id}/versions", authed(http.HandlerFunc(versionsH.List)))
	mux.Handle("POST /api/v1/files/{id}/versions", authed(http.HandlerFunc(versionsH.UploadVersion)))
	mux.Handle("GET /api/v1/files/{id}/versions/{versionId}/download",
		authed(http.HandlerFunc(versionsH.DownloadVersion)))
	mux.Handle("POST /api/v1/files/{id}/versions/{versionId}/restore",
		authed(http.HandlerFunc(versionsH.Restore)))
	mux.Handle("DELETE /api/v1/files/{id}/versions/{versionId}",
		authed(http.HandlerFunc(versionsH.DeleteVersion)))

	// --- Phase 2: chunked resumable uploads -----------------------------------
	uploadsH := uploads.NewHandler(uploadsSvc)
	mux.Handle("POST /api/v1/uploads/batch", authed(http.HandlerFunc(uploadsH.Batch)))
	mux.Handle("POST /api/v1/uploads/init", authed(http.HandlerFunc(uploadsH.Init)))
	mux.Handle("PUT /api/v1/uploads/{id}/chunk/{index}", authed(http.HandlerFunc(uploadsH.Chunk)))
	mux.Handle("GET /api/v1/uploads/{id}/status", authed(http.HandlerFunc(uploadsH.Status)))
	mux.Handle("POST /api/v1/uploads/{id}/complete", authed(http.HandlerFunc(uploadsH.Complete)))
	mux.Handle("DELETE /api/v1/uploads/{id}", authed(http.HandlerFunc(uploadsH.Abort)))

	// --- Phase 6A: dual-role notification center -------------------------------
	notifH := notifications.NewHandler(notifySvc)
	mux.Handle("GET /api/v1/notifications", authed(http.HandlerFunc(notifH.List)))
	mux.Handle("POST /api/v1/notifications/read-all", authed(http.HandlerFunc(notifH.MarkAllRead)))
	mux.Handle("POST /api/v1/notifications/{id}/read", authed(http.HandlerFunc(notifH.MarkRead)))
	mux.Handle("DELETE /api/v1/notifications/{id}", authed(http.HandlerFunc(notifH.Delete)))

	// --- Phase 2: tags ---------------------------------------------------------
	tagsH := tags.NewHandler(tagsSvc)
	mux.Handle("GET /api/v1/tags", authed(http.HandlerFunc(tagsH.List)))
	mux.Handle("POST /api/v1/tags", authed(http.HandlerFunc(tagsH.Create)))
	mux.Handle("DELETE /api/v1/tags/{id}", authed(http.HandlerFunc(tagsH.Delete)))
	mux.Handle("POST /api/v1/files/{id}/tags", authed(http.HandlerFunc(tagsH.AttachFile)))
	mux.Handle("DELETE /api/v1/files/{id}/tags/{tagId}", authed(http.HandlerFunc(tagsH.DetachFile)))

	// --- Phase 5A: sharing engine (owner/recipient scoped via authctx) ------
	sharesH := shares.NewHandler(sharesSvc)
	mux.Handle("GET /api/v1/shares", authed(http.HandlerFunc(sharesH.List)))
	mux.Handle("POST /api/v1/shares", authed(http.HandlerFunc(sharesH.Create)))
	mux.Handle("PATCH /api/v1/shares/{id}", authed(http.HandlerFunc(sharesH.Patch)))
	mux.Handle("DELETE /api/v1/shares/{id}", authed(http.HandlerFunc(sharesH.Delete)))
	mux.Handle("GET /api/v1/shares/recipients", authed(http.HandlerFunc(sharesH.Recipients)))
	mux.Handle("GET /api/v1/shares/{id}/analytics", authed(http.HandlerFunc(sharesH.Analytics)))
	mux.Handle("GET /api/v1/shares/shared-with-me/{shareId}/files",
		authed(http.HandlerFunc(sharesH.SharedWithMeFiles)))
	mux.Handle("GET /api/v1/shares/shared-with-me/{shareId}/download",
		authed(http.HandlerFunc(sharesH.SharedWithMeDownload)))
	// Phase 9C: user share-branding settings + logo.
	mux.Handle("GET /api/v1/shares/branding", authed(http.HandlerFunc(sharesH.BrandingGet)))
	mux.Handle("PATCH /api/v1/shares/branding", authed(http.HandlerFunc(sharesH.BrandingPatch)))
	mux.Handle("POST /api/v1/shares/branding/logo", authed(http.HandlerFunc(sharesH.BrandingLogoUpload)))
	mux.Handle("DELETE /api/v1/shares/branding/logo", authed(http.HandlerFunc(sharesH.BrandingLogoDelete)))

	// Public unauthenticated share endpoints — unlock attempts ride the IP
	// rate limiter; reads/streams are strictly scoped to the shared item.
	sharesPubH := shares.NewPublicHandler(sharesSvc)
	mux.Handle("GET /api/v1/public/shares/{token}", http.HandlerFunc(sharesPubH.Public))
	mux.Handle("POST /api/v1/public/shares/{token}/unlock",
		authLimiter.Middleware(http.HandlerFunc(sharesPubH.Unlock)))
	mux.Handle("GET /api/v1/public/shares/{token}/download", http.HandlerFunc(sharesPubH.Download))
	mux.Handle("POST /api/v1/public/shares/{token}/upload", http.HandlerFunc(sharesPubH.Upload))
	// Phase 9C: public, unauthenticated user share logo stream.
	mux.HandleFunc("GET /api/v1/public/share-logos/{userId}", sharesPubH.PublicLogo)

	// --- admin (auth + admin role) ---------------------------------------------
	// requireAuth is the OUTER wrapper: it authenticates and injects the user,
	// then RequireAdmin checks the injected role.
	adminOnly := func(h http.Handler) http.Handler {
		return requireAuth(middleware.RequireAdmin(h))
	}
	mux.Handle("GET /api/v1/admin/overview", adminOnly(http.HandlerFunc(adminH.Overview)))
	mux.Handle("GET /api/v1/admin/users", adminOnly(http.HandlerFunc(adminH.ListUsers)))
	mux.Handle("POST /api/v1/admin/users", adminOnly(http.HandlerFunc(adminH.CreateUser)))
	mux.Handle("PATCH /api/v1/admin/users/{id}", adminOnly(http.HandlerFunc(adminH.UpdateUser)))
	mux.Handle("POST /api/v1/admin/users/{id}/reset-password",
		adminOnly(http.HandlerFunc(adminH.ResetPassword)))
	// Phase 8C-2: admin 1-time reset link (15-minute single-use token).
	mux.Handle("POST /api/v1/admin/users/{id}/reset-link",
		adminOnly(http.HandlerFunc(adminH.CreateResetLink)))
	mux.Handle("DELETE /api/v1/admin/users/{id}", adminOnly(http.HandlerFunc(adminH.DeleteUser)))
	mux.Handle("GET /api/v1/admin/settings", adminOnly(http.HandlerFunc(adminH.GetSettings)))
	mux.Handle("PATCH /api/v1/admin/settings", adminOnly(http.HandlerFunc(adminH.UpdateSettings)))
	mux.Handle("GET /api/v1/admin/groups", adminOnly(http.HandlerFunc(adminH.ListGroups)))
	mux.Handle("POST /api/v1/admin/groups", adminOnly(http.HandlerFunc(adminH.CreateGroup)))
	mux.Handle("DELETE /api/v1/admin/groups/{id}", adminOnly(http.HandlerFunc(adminH.DeleteGroup)))
	mux.Handle("POST /api/v1/admin/users/{id}/disconnect", adminOnly(http.HandlerFunc(adminH.DisconnectUser)))
	mux.Handle("POST /api/v1/admin/smtp/test", adminOnly(http.HandlerFunc(adminH.TestSMTP)))
	mux.Handle("POST /api/v1/admin/branding/logo", adminOnly(http.HandlerFunc(adminH.UploadLogo)))
	mux.Handle("DELETE /api/v1/admin/branding/logo", adminOnly(http.HandlerFunc(adminH.DeleteLogo)))
	mux.Handle("GET /api/v1/admin/logs", adminOnly(http.HandlerFunc(adminH.ListLogs)))
	mux.Handle("GET /api/v1/admin/health-checks", adminOnly(http.HandlerFunc(adminH.HealthChecks)))
	mux.Handle("GET /api/v1/admin/encryption/status", adminOnly(http.HandlerFunc(adminH.EncryptionStatus)))
	mux.Handle("POST /api/v1/admin/encryption/migrate-legacy", adminOnly(http.HandlerFunc(adminH.MigrateLegacy)))
	// Phase 6B: admin backups & maintenance hub (strictly admin).
	mux.Handle("GET /api/v1/admin/backups", adminOnly(http.HandlerFunc(adminH.ListBackups)))
	mux.Handle("POST /api/v1/admin/backups", adminOnly(http.HandlerFunc(adminH.CreateBackup)))
	mux.Handle("GET /api/v1/admin/backups/{filename}/download",
		adminOnly(http.HandlerFunc(adminH.DownloadBackup)))
	mux.Handle("DELETE /api/v1/admin/backups/{filename}", adminOnly(http.HandlerFunc(adminH.DeleteBackup)))
	mux.Handle("POST /api/v1/admin/maintenance/clean-temp", adminOnly(http.HandlerFunc(adminH.CleanTemp)))
	mux.Handle("POST /api/v1/admin/maintenance/recalculate-quotas",
		adminOnly(http.HandlerFunc(adminH.RecalcQuotas)))
	// Phase 11C: on-demand run of the auto-trash retention janitor.
	mux.Handle("POST /api/v1/admin/maintenance/purge-trash", adminOnly(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			purged, bytes, err := filesSvc.PurgeExpiredTrash(r.Context())
			if err != nil {
				apierr.Write(w, err)
				return
			}
			response.OK(w, map[string]interface{}{"purged": purged, "bytes_reclaimed": bytes})
		})))
	// Phase 6A: live online users monitor (strictly admin — 403 otherwise)
	// and the in-app announcement broadcast composer.
	mux.Handle("GET /api/v1/admin/online-users", adminOnly(http.HandlerFunc(adminH.OnlineUsers)))
	mux.Handle("POST /api/v1/admin/notifications/broadcast", adminOnly(http.HandlerFunc(notifH.Broadcast)))
	// Phase 13: force an immediate fresh update check (admin, rate-limited 30s).
	mux.Handle("POST /api/v1/admin/system/check-update", adminOnly(http.HandlerFunc(adminH.CheckUpdateHandler)))

	// Unknown API routes: envelope 404, never the SPA shell.
	mux.HandleFunc("/api/", func(w http.ResponseWriter, req *http.Request) {
		response.Fail(w, http.StatusNotFound, "not_found", "no such API route")
	})

	// --- Phase 5B: native WebDAV sync server (desktop + mobile) ----------------
	// Mounted outside the SPA catch-all; the JSON BodyLimit middleware only
	// caps /api/ paths, so WebDAV PUT bodies stream unbounded (quota-capped).
	mux.Handle("/webdav", webdavH)
	mux.Handle("/webdav/", webdavH)

	return mux
}
