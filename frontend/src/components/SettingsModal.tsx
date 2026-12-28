import React, { useEffect, useRef, useState } from 'react';
import {
  Download,
  Eye,
  FlaskConical,
  Minus,
  Plus,
  Power,
  RefreshCw,
  Upload,
  X,
} from 'lucide-react';
import {
  ZOOM_DEFAULT,
  ZOOM_MAX,
  ZOOM_MIN,
  ZOOM_STEP,
  type Champion,
  type LCURunePage,
  type Settings,
  type UpdateStatus,
} from '../types/models';
import type { TranslationKey } from '../i18n/translations';
import { bridge } from '../api/bridge';

interface SettingsModalProps {
  settings: Settings;
  champions: Champion[];
  lcuConnected: boolean;
  updateStatus: UpdateStatus;
  onUpdateSettings: (next: Settings) => Promise<void>;
  onCheckUpdates: () => Promise<void>;
  onInstallUpdate: () => Promise<void>;
  onForceRefreshData: () => Promise<void>;
  onExportBackup: () => Promise<void>;
  onImportBackup: (rawJson: string) => Promise<void>;
  onClose: () => void;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

export const SettingsModal: React.FC<SettingsModalProps> = ({
  settings,
  champions,
  lcuConnected,
  updateStatus,
  onUpdateSettings,
  onCheckUpdates,
  onInstallUpdate,
  onForceRefreshData,
  onExportBackup,
  onImportBackup,
  onClose,
  t,
}) => {
  const [lcuPages, setLcuPages] = useState<LCURunePage[]>([]);
  const [simChampId, setSimChampId] = useState<number>(champions[0]?.id ?? 103);
  const [simMapId, setSimMapId] = useState<number>(11);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const loadLcuPages = async () => {
    if (!lcuConnected) return;
    try {
      const pages = await bridge.getLCURunePages();
      setLcuPages(pages.filter((p) => p.isEditable));
    } catch {
      setLcuPages([]);
    }
  };

  useEffect(() => {
    loadLcuPages();
  }, [lcuConnected]);

  const zoom = settings.zoomPercent || ZOOM_DEFAULT;

  const patch = (partial: Partial<Settings>) => {
    void onUpdateSettings({ ...settings, ...partial });
  };

  const handleFileSelected = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    const text = await file.text();
    await onImportBackup(text);
    e.target.value = '';
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-card" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <h2>{t('settingsTitle')}</h2>
          <button className="win-btn" onClick={onClose} aria-label={t('close')}>
            <X size={16} />
          </button>
        </div>

        <div className="modal-body">
          {/* General: Language & Flash Key */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secGeneral')}</div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('languageLabel')}</div>
              </div>
              <div className="segmented">
                <button
                  className={settings.language === 'es_ES' ? 'active' : ''}
                  onClick={() => patch({ language: 'es_ES' })}
                >
                  Español
                </button>
                <button
                  className={settings.language === 'en_US' ? 'active' : ''}
                  onClick={() => patch({ language: 'en_US' })}
                >
                  English
                </button>
              </div>
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('zoomLabel')}</div>
                <div className="setting-desc">{t('zoomDesc')}</div>
              </div>
              <div className="zoom-control">
                <button
                  className="zoom-step-btn"
                  disabled={zoom <= ZOOM_MIN}
                  onClick={() => patch({ zoomPercent: Math.max(ZOOM_MIN, zoom - ZOOM_STEP) })}
                  title={t('zoomOut')}
                  aria-label={t('zoomOut')}
                >
                  <Minus size={13} />
                </button>
                <input
                  className="zoom-slider"
                  type="range"
                  min={ZOOM_MIN}
                  max={ZOOM_MAX}
                  step={ZOOM_STEP}
                  value={zoom}
                  onChange={(e) => patch({ zoomPercent: Number(e.target.value) })}
                  aria-label={t('zoomLabel')}
                />
                <button
                  className="zoom-step-btn"
                  disabled={zoom >= ZOOM_MAX}
                  onClick={() => patch({ zoomPercent: Math.min(ZOOM_MAX, zoom + ZOOM_STEP) })}
                  title={t('zoomIn')}
                  aria-label={t('zoomIn')}
                >
                  <Plus size={13} />
                </button>
                <button
                  className={`zoom-value-btn ${zoom !== ZOOM_DEFAULT ? 'modified' : ''}`}
                  onClick={() => {
                    if (zoom !== ZOOM_DEFAULT) patch({ zoomPercent: ZOOM_DEFAULT });
                  }}
                  title={zoom !== ZOOM_DEFAULT ? t('zoomReset') : undefined}
                >
                  {zoom}%
                </button>
              </div>
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('flashKeyLabel')}</div>
                <div className="setting-desc">{t('flashKeyDesc')}</div>
              </div>
              <div className="segmented">
                <button
                  className={settings.flashKey === 'D' ? 'active' : ''}
                  onClick={() => patch({ flashKey: 'D' })}
                >
                  D
                </button>
                <button
                  className={settings.flashKey === 'F' ? 'active' : ''}
                  onClick={() => patch({ flashKey: 'F' })}
                >
                  F
                </button>
              </div>
            </div>
          </section>

          {/* Champ Select Automation */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secAutomation')}</div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('showOnChampSelectLabel')}</div>
                <div className="setting-desc">{t('showOnChampSelectDesc')}</div>
              </div>
              <button
                className={`switch ${settings.showOnChampSelect ? 'on' : ''}`}
                onClick={() => patch({ showOnChampSelect: !settings.showOnChampSelect })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('autoImportLabel')}</div>
                <div className="setting-desc">{t('autoImportDesc')}</div>
              </div>
              <button
                className={`switch ${settings.autoImportOnLockIn ? 'on' : ''}`}
                onClick={() => patch({ autoImportOnLockIn: !settings.autoImportOnLockIn })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('autoSpellsLabel')}</div>
                <div className="setting-desc">{t('autoSpellsDesc')}</div>
              </div>
              <button
                className={`switch ${settings.autoImportSpells ? 'on' : ''}`}
                onClick={() => patch({ autoImportSpells: !settings.autoImportSpells })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('autoSyncItemsLabel')}</div>
                <div className="setting-desc">{t('autoSyncItemsDesc')}</div>
              </div>
              <button
                className={`switch ${settings.autoSyncLinkedItems ? 'on' : ''}`}
                onClick={() => patch({ autoSyncLinkedItems: !settings.autoSyncLinkedItems })}
              />
            </div>
          </section>

          {/* LCU Dedicated Editable Slot */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secLcuSlot')}</div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('lcuSlotLabel')}</div>
                <div className="setting-desc">{t('lcuSlotDesc')}</div>
              </div>
              <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                <select
                  className="select-field"
                  style={{ maxWidth: 230 }}
                  value={settings.managedRunePageId}
                  onChange={(e) => patch({ managedRunePageId: Number(e.target.value) })}
                >
                  <option value={0}>{t('lcuSlotAuto')}</option>
                  {lcuPages.map((p) => (
                    <option key={p.id} value={p.id}>
                      {p.name} (#{p.id})
                    </option>
                  ))}
                </select>
                <button
                  className="btn btn-secondary btn-icon"
                  disabled={!lcuConnected}
                  onClick={loadLcuPages}
                  title={t('lcuRefreshPages')}
                >
                  <RefreshCw size={13} />
                </button>
              </div>
            </div>
          </section>

          {/* Performance & Dormant Mode */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secPerformance')}</div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('dormantModeLabel')}</div>
                <div className="setting-desc">{t('dormantModeDesc')}</div>
              </div>
              <button
                className={`switch ${settings.dormantModeInGame ? 'on' : ''}`}
                onClick={() => patch({ dormantModeInGame: !settings.dormantModeInGame })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('hideInGameLabel')}</div>
                <div className="setting-desc">{t('hideInGameDesc')}</div>
              </div>
              <button
                className={`switch ${settings.hideToTrayInGame ? 'on' : ''}`}
                onClick={() => patch({ hideToTrayInGame: !settings.hideToTrayInGame })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('minimizeCloseLabel')}</div>
                <div className="setting-desc">{t('minimizeCloseDesc')}</div>
              </div>
              <button
                className={`switch ${settings.minimizeToTrayOnClose ? 'on' : ''}`}
                onClick={() => patch({ minimizeToTrayOnClose: !settings.minimizeToTrayOnClose })}
              />
            </div>
          </section>

          {/* In-Game Quick Notes Overlay */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secOverlay')}</div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('overlayEnabledLabel')}</div>
                <div className="setting-desc">{t('overlayEnabledDesc')}</div>
              </div>
              <button
                className={`switch ${settings.overlayEnabled ? 'on' : ''}`}
                onClick={() => patch({ overlayEnabled: !settings.overlayEnabled })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('overlayHotkeyLabel')}</div>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <div className="segmented">
                  {(['Ctrl+X', 'Alt+X', 'Ctrl+Shift+X', 'F9'] as const).map((hk) => (
                    <button
                      key={hk}
                      className={(settings.overlayHotkey || 'Ctrl+X') === hk ? 'active' : ''}
                      onClick={() => patch({ overlayHotkey: hk })}
                    >
                      {hk}
                    </button>
                  ))}
                </div>
                <button
                  className="btn btn-secondary"
                  style={{ height: 30, padding: '0 10px' }}
                  onClick={() => {
                    onClose();
                    void bridge.toggleNotesOverlay();
                  }}
                >
                  <Eye size={13} />
                  {t('overlayTestBtn')}
                </button>
              </div>
            </div>
          </section>

          {/* Automatic Updates */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secUpdates')}</div>

            <div className="setting-row">
              <div>
                <div className="setting-label">{t('autoUpdateLabel')}</div>
                <div className="setting-desc">{t('autoUpdateDesc')}</div>
              </div>
              <button
                className={`switch ${settings.autoUpdate ? 'on' : ''}`}
                onClick={() => patch({ autoUpdate: !settings.autoUpdate })}
              />
            </div>

            <div className="setting-row">
              <div>
                <div className="setting-label">
                  {t('appVersionLabel')}: v{updateStatus.currentVersion || '1.0.0'}
                </div>
                <div className="setting-desc">
                  {updateStatus.state === 'checking'
                    ? t('checkingUpdates')
                    : updateStatus.state === 'up_to_date'
                      ? t('updateUpToDate')
                      : updateStatus.state === 'downloading'
                        ? t('updateDownloading', {
                            v: updateStatus.latestVersion || '',
                            p: updateStatus.progress ?? 0,
                          })
                        : updateStatus.state === 'restarting'
                          ? t('updateRestarting', { v: updateStatus.latestVersion || '' })
                          : updateStatus.state === 'error' && updateStatus.error
                            ? updateStatus.error
                            : updateStatus.latestVersion &&
                                (updateStatus.state === 'available' || updateStatus.state === 'ready')
                              ? `v${updateStatus.latestVersion}`
                              : ''}
                </div>
              </div>
              <div style={{ display: 'flex', gap: 6 }}>
                {updateStatus.state === 'available' || updateStatus.state === 'ready' ? (
                  <button className="btn btn-brass" onClick={onInstallUpdate}>
                    <Download size={13} />
                    {updateStatus.state === 'ready'
                      ? t('updateReadyBtn', { v: updateStatus.latestVersion || '' })
                      : t('updateAvailableBtn', { v: updateStatus.latestVersion || '' })}
                  </button>
                ) : (
                  <button
                    className="btn btn-secondary"
                    disabled={
                      updateStatus.state === 'checking' ||
                      updateStatus.state === 'downloading' ||
                      updateStatus.state === 'restarting'
                    }
                    onClick={onCheckUpdates}
                  >
                    <RefreshCw
                      size={13}
                      className={
                        updateStatus.state === 'checking' || updateStatus.state === 'downloading'
                          ? 'spin'
                          : ''
                      }
                    />
                    {updateStatus.state === 'checking'
                      ? t('checkingUpdates')
                      : t('checkUpdatesBtn')}
                  </button>
                )}
              </div>
            </div>
          </section>

          {/* Backup & Patch Refresh */}
          <section className="settings-section">
            <div className="settings-section-title">{t('secBackup')}</div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
              <button className="btn btn-secondary" onClick={onExportBackup}>
                <Download size={13} />
                {t('exportJson')}
              </button>
              <button
                className="btn btn-secondary"
                onClick={() => fileInputRef.current?.click()}
              >
                <Upload size={13} />
                {t('importJson')}
              </button>
              <input
                ref={fileInputRef}
                type="file"
                accept=".json,application/json"
                style={{ display: 'none' }}
                onChange={handleFileSelected}
              />
              <button className="btn btn-secondary" onClick={onForceRefreshData}>
                <RefreshCw size={13} />
                {t('refreshPatchData')}
              </button>
            </div>
          </section>

          {/* Champ Select Simulator */}
          <section className="settings-section">
            <div className="settings-section-title">
              <FlaskConical size={12} style={{ verticalAlign: '-1px', marginRight: 5 }} />
              {t('secSimulator')}
            </div>
            <div className="setting-desc">{t('simulatorDesc')}</div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, alignItems: 'center' }}>
              <select
                className="select-field"
                value={simChampId}
                onChange={(e) => setSimChampId(Number(e.target.value))}
              >
                {champions.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
              <div className="segmented">
                <button
                  className={simMapId === 11 ? 'active' : ''}
                  onClick={() => setSimMapId(11)}
                >
                  {t('modeSR')}
                </button>
                <button
                  className={simMapId === 12 ? 'active' : ''}
                  onClick={() => setSimMapId(12)}
                >
                  {t('modeARAM')}
                </button>
              </div>
              <button
                className="btn btn-secondary"
                onClick={async () => {
                  await bridge.simulateChampSelect(simChampId, simMapId, false);
                  onClose();
                }}
              >
                {t('simulateHover')}
              </button>
              <button
                className="btn btn-brass"
                onClick={async () => {
                  await bridge.simulateChampSelect(simChampId, simMapId, true);
                  onClose();
                }}
              >
                {t('simulateLock')}
              </button>
            </div>
          </section>

          <div
            style={{
              display: 'flex',
              justifyContent: 'space-between',
              paddingTop: 10,
              borderTop: '1px solid var(--brass-hairline)',
            }}
          >
            <button className="btn btn-danger" onClick={() => bridge.quitApp()}>
              <Power size={13} />
              {t('quitApp')}
            </button>
            <button className="btn btn-secondary" onClick={onClose}>
              {t('close')}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
