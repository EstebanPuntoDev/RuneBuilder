import React, { useEffect, useMemo, useRef, useState } from 'react';
import { Compass, Search, Sparkles } from 'lucide-react';
import type { Champion, RunePage } from '../types/models';
import type { TranslationKey } from '../i18n/translations';

interface CommandPaletteProps {
  champions: Champion[];
  runePages: RunePage[];
  onSelectChampion: (champId: number) => void;
  onSelectPage: (page: RunePage) => void;
  onClose: () => void;
  t: (k: TranslationKey) => string;
}

type ResultEntry =
  | { kind: 'page'; page: RunePage; champ?: Champion }
  | { kind: 'champ'; champ: Champion }
  | { kind: 'general' };

export const CommandPalette: React.FC<CommandPaletteProps> = ({
  champions,
  runePages,
  onSelectChampion,
  onSelectPage,
  onClose,
  t,
}) => {
  const [query, setQuery] = useState('');
  const [cursor, setCursor] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  const champMap = useMemo(() => {
    const m = new Map<number, Champion>();
    for (const c of champions) m.set(c.id, c);
    return m;
  }, [champions]);

  const results = useMemo<ResultEntry[]>(() => {
    const q = query.trim().toLowerCase();
    const out: ResultEntry[] = [];

    // Matching saved pages first
    for (const p of runePages) {
      const champ = champMap.get(p.championId);
      const match =
        !q ||
        p.name.toLowerCase().includes(q) ||
        p.tags.some((tg) => tg.toLowerCase().includes(q)) ||
        (champ && champ.name.toLowerCase().includes(q));
      if (match) {
        out.push({ kind: 'page', page: p, champ });
      }
      if (out.length >= 8) break;
    }

    if (!q || t('generalSection').toLowerCase().includes(q)) {
      out.push({ kind: 'general' });
    }

    for (const c of champions) {
      if (!q || c.name.toLowerCase().includes(q) || c.key.toLowerCase().includes(q)) {
        out.push({ kind: 'champ', champ: c });
      }
      if (out.length >= 24) break;
    }

    return out;
  }, [query, runePages, champions, champMap, t]);

  useEffect(() => {
    setCursor(0);
  }, [query]);

  const execute = (entry: ResultEntry | undefined) => {
    if (!entry) return;
    if (entry.kind === 'page') onSelectPage(entry.page);
    else if (entry.kind === 'champ') onSelectChampion(entry.champ.id);
    else onSelectChampion(0);
    onClose();
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="cmd-card" onClick={(e) => e.stopPropagation()}>
        <div className="cmd-input-row">
          <Search size={16} color="#c8aa6e" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('quickSearch')}
            onKeyDown={(e) => {
              if (e.key === 'Escape') onClose();
              else if (e.key === 'ArrowDown') {
                e.preventDefault();
                setCursor((c) => Math.min(c + 1, results.length - 1));
              } else if (e.key === 'ArrowUp') {
                e.preventDefault();
                setCursor((c) => Math.max(c - 1, 0));
              } else if (e.key === 'Enter') {
                e.preventDefault();
                execute(results[cursor]);
              }
            }}
          />
          <span className="kbd-hint">ESC</span>
        </div>

        <div className="cmd-results">
          {results.map((entry, idx) => {
            const active = idx === cursor;
            if (entry.kind === 'page') {
              return (
                <button
                  key={`p-${entry.page.id}`}
                  className={`cmd-item ${active ? 'highlighted' : ''}`}
                  onMouseEnter={() => setCursor(idx)}
                  onClick={() => execute(entry)}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                    {entry.champ ? (
                      <img
                        src={entry.champ.iconUrl}
                        alt=""
                        style={{ width: 24, height: 24, borderRadius: 4 }}
                      />
                    ) : (
                      <Sparkles size={16} color="#c8aa6e" />
                    )}
                    <div>
                      <div style={{ fontWeight: 600, color: 'var(--parchment)' }}>
                        {entry.page.name}
                      </div>
                      <div style={{ fontSize: 11, color: 'var(--text-secondary)' }}>
                        {entry.champ ? entry.champ.name : t('generalSection')}
                      </div>
                    </div>
                  </div>
                  <span className="mini-count">{entry.page.mode}</span>
                </button>
              );
            }
            if (entry.kind === 'general') {
              return (
                <button
                  key="general"
                  className={`cmd-item ${active ? 'highlighted' : ''}`}
                  onMouseEnter={() => setCursor(idx)}
                  onClick={() => execute(entry)}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                    <Compass size={16} color="#c8aa6e" />
                    <span style={{ fontWeight: 600 }}>{t('generalSection')}</span>
                  </div>
                </button>
              );
            }
            return (
              <button
                key={`c-${entry.champ.id}`}
                className={`cmd-item ${active ? 'highlighted' : ''}`}
                onMouseEnter={() => setCursor(idx)}
                onClick={() => execute(entry)}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                  <img
                    src={entry.champ.iconUrl}
                    alt=""
                    style={{ width: 24, height: 24, borderRadius: 4 }}
                  />
                  <span style={{ fontWeight: 600 }}>{entry.champ.name}</span>
                </div>
                <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                  {entry.champ.title}
                </span>
              </button>
            );
          })}
        </div>
      </div>
    </div>
  );
};
