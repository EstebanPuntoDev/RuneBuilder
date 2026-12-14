import React from 'react';
import { Minus, Search, Settings as SettingsIcon, Square, X } from 'lucide-react';
import type { Champion, LCUStatus } from '../types/models';
import type { TranslationKey } from '../i18n/translations';
import { bridge } from '../api/bridge';

interface TitleBarProps {
  version: string;
  offline: boolean;
  lcuStatus: LCUStatus;
  activeChamp?: Champion;
  language: 'es_ES' | 'en_US';
  onToggleLanguage: () => void;
  onOpenSearch: () => void;
  onOpenSettings: () => void;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

export const TitleBar: React.FC<TitleBarProps> = ({
  version,
  offline,
  lcuStatus,
  activeChamp,
  language,
  onToggleLanguage,
  onOpenSearch,
  onOpenSettings,
  t,
}) => {
  const pillClass = lcuStatus.champSelect.active
    ? 'lcu-pill champselect'
    : lcuStatus.inGame
      ? 'lcu-pill ingame'
      : lcuStatus.connected
        ? 'lcu-pill connected'
        : 'lcu-pill';

  let pillText = t('waitingClient');
  if (lcuStatus.champSelect.active) {
    const champLabel = activeChamp ? ` · ${activeChamp.name}` : '';
    const stateLabel = lcuStatus.champSelect.isLockedIn
      ? ` (${t('lockedIn')})`
      : lcuStatus.champSelect.isHovering
        ? ` (${t('hovering')})`
        : '';
    const simTag = lcuStatus.champSelect.simulated ? ` [${t('simulated')}]` : '';
    pillText = `${t('inChampSelect')}${champLabel}${stateLabel}${simTag}`;
  } else if (lcuStatus.inGame) {
    pillText = t('inGameDormant');
  } else if (lcuStatus.connected) {
    pillText = lcuStatus.summoner?.displayName
      ? `${t('clientConnected')} · ${lcuStatus.summoner.displayName}`
      : t('clientConnected');
  }

  return (
    <header className="titlebar">
      <div className="titlebar-left">
        <div className="brand-mark">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <path
              d="M12 2L20.5 7V17L12 22L3.5 17V7L12 2Z"
              stroke="#C8AA6E"
              strokeWidth="1.5"
              fill="rgba(200,170,110,0.08)"
            />
            <path
              d="M12 6L16.5 12L12 18L7.5 12L12 6Z"
              stroke="#E2C994"
              strokeWidth="1.4"
              fill="rgba(200,170,110,0.22)"
            />
            <circle cx="12" cy="12" r="2" fill="#F0E6D2" />
          </svg>
          <span className="brand-title">{t('appName')}</span>
        </div>

        {version && (
          <span className={`patch-badge ${offline ? 'offline' : ''}`}>
            {offline ? t('offlineMode') : `${t('patch')} ${version}`}
          </span>
        )}
      </div>

      <div className="titlebar-center">
        <div className={pillClass}>
          <span className="status-dot" />
          <span>{pillText}</span>
          {lcuStatus.champSelect.simulated && (
            <button
              className="no-drag"
              style={{
                marginLeft: 6,
                fontSize: 10,
                color: '#e2c994',
                textDecoration: 'underline',
              }}
              onClick={() => bridge.stopSimulation()}
            >
              {t('stopSim')}
            </button>
          )}
        </div>
      </div>

      <div className="titlebar-right no-drag">
        <button className="title-btn" onClick={onOpenSearch} title={t('quickSearch')}>
          <Search size={13} />
          <span className="kbd-hint">{t('searchShortcut')}</span>
        </button>

        <button className="title-btn" onClick={onToggleLanguage}>
          {language === 'es_ES' ? 'ES' : 'EN'}
        </button>

        <button className="title-btn" onClick={onOpenSettings} title={t('settings')}>
          <SettingsIcon size={14} />
        </button>

        <div className="win-controls">
          <button
            className="win-btn"
            onClick={() => bridge.windowMinimize()}
            aria-label="Minimize"
          >
            <Minus size={14} />
          </button>
          <button
            className="win-btn"
            onClick={() => bridge.windowToggleMaximize()}
            aria-label="Maximize"
          >
            <Square size={11} />
          </button>
          <button
            className="win-btn close"
            onClick={() => bridge.windowClose()}
            title={t('minimizeToTray')}
            aria-label="Close"
          >
            <X size={15} />
          </button>
        </div>
      </div>
    </header>
  );
};
