// Personal > Profile (Phase 4B): three symmetric cards across the full
// canvas — Profile Photo (72px preview + upload/remove), Personal
// Information (display name, phone, bio, timezone), and Account Identity
// (username + email with inline current-password confirmation).
import { useRef, useState, type FormEvent } from "react";
import { Camera, Trash2 } from "lucide-react";
import { useAuth, authActions } from "../../stores/auth";
import * as authApi from "../../api/auth";
import { ApiError } from "../../api/client";
import { Button, Field, PasswordInput, TextInput } from "../../components/controls";
import UserAvatar from "../../components/UserAvatar";
import { SettingsSection } from "../../components/SettingsLayout";
import { toast } from "../../components/Toast";

const MAX_AVATAR_BYTES = 2 * 1024 * 1024;
const AVATAR_TYPES = ["image/png", "image/jpeg", "image/webp"];

export default function ProfileSettings() {
  const { user } = useAuth();
  const fileRef = useRef<HTMLInputElement>(null);

  const [displayName, setDisplayName] = useState(user?.display_name ?? "");
  const [phone, setPhone] = useState(user?.phone ?? "");
  const [bio, setBio] = useState(user?.bio ?? "");
  const [timezone, setTimezone] = useState(user?.timezone ?? "UTC");
  const [personalBusy, setPersonalBusy] = useState(false);

  const [username, setUsername] = useState(user?.username ?? "");
  const [email, setEmail] = useState(user?.email ?? "");
  const [currentPassword, setCurrentPassword] = useState("");
  const [identityBusy, setIdentityBusy] = useState(false);
  const [identityError, setIdentityError] = useState<string | null>(null);

  const [avatarBusy, setAvatarBusy] = useState(false);

  if (!user) return null;

  const personalDirty =
    displayName.trim() !== user.display_name ||
    phone.trim() !== user.phone ||
    bio.trim() !== user.bio ||
    timezone.trim() !== user.timezone;

  const identityChanged =
    username.trim() !== user.username || email.trim().toLowerCase() !== user.email;

  const onPickPhoto = async (file: File | undefined) => {
    if (!file) return;
    if (!AVATAR_TYPES.includes(file.type)) {
      toast("Photo must be PNG, JPG, or WebP.", "error");
      return;
    }
    if (file.size > MAX_AVATAR_BYTES) {
      toast("Photo must be 2 MB or smaller.", "error");
      return;
    }
    setAvatarBusy(true);
    try {
      await authApi.uploadAvatar(file);
      await authActions.refreshMe();
      toast("Profile photo updated");
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Photo upload failed", "error");
    } finally {
      setAvatarBusy(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  };

  const onRemovePhoto = async () => {
    setAvatarBusy(true);
    try {
      await authApi.deleteAvatar();
      await authActions.refreshMe();
      toast("Profile photo removed");
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Photo removal failed", "error");
    } finally {
      setAvatarBusy(false);
    }
  };

  const onSavePersonal = async (e: FormEvent) => {
    e.preventDefault();
    setPersonalBusy(true);
    try {
      await authApi.updateProfile({
        display_name: displayName.trim(),
        phone: phone.trim(),
        bio: bio.trim(),
        timezone: timezone.trim() || "UTC",
      });
      await authActions.refreshMe();
      toast("Personal information saved");
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Save failed", "error");
    } finally {
      setPersonalBusy(false);
    }
  };

  const onSaveIdentity = async (e: FormEvent) => {
    e.preventDefault();
    setIdentityError(null);
    setIdentityBusy(true);
    try {
      const body: authApi.UpdateProfileBody = { display_name: user.display_name };
      if (username.trim() !== user.username) body.username = username.trim();
      if (email.trim().toLowerCase() !== user.email) body.email = email.trim().toLowerCase();
      if (identityChanged) body.current_password = currentPassword;
      const res = await authApi.updateProfile(body);
      setUsername(res.user.username);
      setEmail(res.user.email);
      setCurrentPassword("");
      await authActions.refreshMe();
      toast("Account identity saved");
    } catch (err) {
      setIdentityError(err instanceof ApiError ? err.message : "Save failed");
    } finally {
      setIdentityBusy(false);
    }
  };

  return (
    <div className="w-full space-y-5" data-profile-page="true">
      {/* ── Profile Photo card ── */}
      <SettingsSection title="Profile photo">
        <div className="flex flex-col sm:flex-row items-start sm:items-center gap-4 px-4 py-4">
          <UserAvatar user={user} size={56} solid className="ring-1 ring-[var(--border-subtle)]" />
          <div className="space-y-2">
            <p className="text-[12.5px] text-secondary leading-relaxed max-w-md">
              PNG, JPG, or WebP — 2 MB maximum. Your photo appears in the header, profile menu,
              accounts table, and privacy page.
            </p>
            <div className="flex flex-wrap items-center gap-2">
              <input
                ref={fileRef}
                type="file"
                accept="image/png,image/jpeg,image/webp"
                className="hidden"
                data-avatar-input="true"
                onChange={(e) => void onPickPhoto(e.target.files?.[0])}
              />
              <Button
                type="button"
                busy={avatarBusy}
                onClick={() => fileRef.current?.click()}
                data-avatar-upload="true"
              >
                <Camera size={14} strokeWidth={1.75} />
                Upload Photo
              </Button>
              {user.has_avatar && (
                <Button type="button" variant="secondary" busy={avatarBusy} onClick={() => void onRemovePhoto()}>
                  <Trash2 size={14} strokeWidth={1.75} />
                  Remove Photo
                </Button>
              )}
            </div>
          </div>
        </div>
      </SettingsSection>

      {/* ── Personal Information — balanced 2-column pairs ── */}
      <form onSubmit={onSavePersonal}>
        <SettingsSection
          title="Personal information"
          description="How you are identified across the workspace."
          footer={
            <>
              {personalDirty ? (
                <span data-profile-unsaved="true" className="text-[12px] font-semibold rounded-full px-2.5 py-1 bg-warning/15 text-warning">
                  Unsaved changes
                </span>
              ) : (
                <span className="text-[12.5px] text-tertiary">No unsaved changes</span>
              )}
              <Button type="submit" busy={personalBusy} disabled={!personalDirty}>
                Save changes
              </Button>
            </>
          }
        >
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5 px-4 py-4">
            <Field label="Display name">
              <TextInput
                aria-label="Display name"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                maxLength={64}
                placeholder={user.username}
              />
            </Field>
            <Field label="Phone number" hint="Optional — shown to admins in the accounts table.">
              <TextInput
                aria-label="Phone number"
                value={phone}
                onChange={(e) => setPhone(e.target.value)}
                maxLength={64}
                placeholder="+8801XXXXXXXXX"
                data-profile-phone="true"
              />
            </Field>
            <Field label="Timezone" hint="IANA-style name, e.g. Asia/Dhaka, UTC.">
              <TextInput
                aria-label="Timezone"
                value={timezone}
                onChange={(e) => setTimezone(e.target.value)}
                maxLength={64}
                placeholder="UTC"
              />
            </Field>
            <Field label="Short bio" hint="A few lines about you (max 500 characters).">
              <textarea
                aria-label="Short bio"
                value={bio}
                onChange={(e) => setBio(e.target.value)}
                maxLength={500}
                rows={3}
                data-profile-bio="true"
                className="w-full rounded-lg border border-[var(--border-strong)] bg-[var(--canvas-input)] px-3 py-2 text-[13.5px] text-primary placeholder:text-tertiary outline-none focus:bg-[var(--canvas-surface)] focus:border-accent focus:ring-2 focus:ring-accent/25 transition-colors resize-y"
                placeholder="System administrator, coffee-driven, privacy-first…"
              />
            </Field>
          </div>
        </SettingsSection>
      </form>

      {/* ── Account Identity card ── */}
      <form onSubmit={onSaveIdentity}>
        <SettingsSection
          title="Account identity"
          description="Your sign-in username and email. Changing either requires your current password."
          footer={
            <>
              {identityChanged ? (
                <span data-identity-unsaved="true" className="text-[12px] font-semibold rounded-full px-2.5 py-1 bg-warning/15 text-warning">
                  Unsaved changes
                </span>
              ) : (
                <span className="text-[12.5px] text-tertiary">No unsaved changes</span>
              )}
              <Button type="submit" busy={identityBusy} disabled={!identityChanged}>
                Save changes
              </Button>
            </>
          }
        >
          {identityError && (
            <div className="px-4 pt-3.5">
              <div className="rounded-lg bg-danger/10 px-3 py-2 text-[12.5px] text-danger">
                {identityError}
              </div>
            </div>
          )}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5 px-4 py-4">
            <Field label="Username">
              <TextInput
                aria-label="Username"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                maxLength={32}
                spellCheck={false}
                data-profile-username="true"
              />
            </Field>
            <Field label="Email address">
              <TextInput
                aria-label="Email address"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                maxLength={254}
                data-profile-email="true"
              />
            </Field>
          </div>
          {identityChanged && (
            <div className="px-4 pt-3.5" data-identity-confirm="true">
              <p className="text-[12.5px] text-warning font-medium mb-2">
                Confirm current password to change username or email
              </p>
              <PasswordInput
                aria-label="Current password"
                value={currentPassword}
                onChange={(e) => setCurrentPassword(e.target.value)}
                placeholder="••••••••"
                autoComplete="current-password"
                className="max-w-sm"
              />
            </div>
          )}
        </SettingsSection>
      </form>
    </div>
  );
}
