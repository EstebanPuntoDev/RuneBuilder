import React, { useEffect, useMemo, useState } from 'react';
import {
  AlertCircle,
  Check,
  CloudDownload,
  Globe,
  Layers,
  Link2,
  Package,
  Sparkles,
  X,
} from 'lucide-react';
import { bridge } from '../api/bridge';
import type {
  Champion,
  GameDataBundle,
  Item,
  Rune,
  SkillCappedGuide,
  StatShard,
  SummonerSpell,
} from '../types/models';
import type { TranslationKey } from '../i18n/translations';
import { useTooltip } from './Tooltip';

export interface SkillCappedImportOptions {
  includeRunes: boolean;
  includeItems: boolean;
  markPrimary: boolean;
  translateBlocks: boolean;
}

interface SkillCappedModalProps {
  selectedChampion?: Champion;
  gameData: GameDataBundle;
  flashKey: 'D' | 'F';
  language: 'es_ES' | 'en_US';
  existingPagesCountForChamp: number;
  onImportGuides: (guides: SkillCappedGuide[], opts: SkillCappedImportOptions) => Promise<void>;
  onClose: () => void;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

const ALL_ROLES = [
  { slug: 'top', label: 'Top' },
  { slug: 'jungle', label: 'Jungle' },
  { slug: 'mid', label: 'Mid' },
  { slug: 'adc', label: 'ADC' },
  { slug: 'support', label: 'Support' },
] as const;

export function translateBlockTitle(raw: string, translateToEs: boolean): string {
  if (!translateToEs) return raw;
  const key = raw.trim().toLowerCase();
  const map: Record<string, string> = {
    'starting items': 'Objetos Iniciales',
    'starter items': 'Objetos Iniciales',
    'core build': 'Núcleo (Core)',
    'core items': 'Núcleo (Core)',
    'boots': 'Botas',
    'fourth item options': '4.º Objeto',
    'fifth item options': '5.º Objeto',
    'sixth item options': '6.º Objeto',
    'sixth and seventh items': '6.º y 7.º Objeto',
    'situational': 'Situacionales',
    'situational items': 'Situacionales',
    'early items': 'Objetos Tempranos',
    'late game': 'Juego Tardío',
  };
  return map[key] ?? raw;
}

export function resolveOrderedSpells(
  spell1Key: string,
  spell2Key: string,
  summonerSpells: SummonerSpell[],
  flashKey: 'D' | 'F',
): [SummonerSpell | undefined, SummonerSpell | undefined] {
  const findByKey = (k: string) =>
    summonerSpells.find((s) => s.key.toLowerCase() === k.toLowerCase());
  let s1 = spell1Key ? findByKey(spell1Key) : undefined;
  let s2 = spell2Key ? findByKey(spell2Key) : undefined;

  if (flashKey === 'D' && s2?.key === 'SummonerFlash') {
    [s1, s2] = [s2, s1];
  } else if (flashKey === 'F' && s1?.key === 'SummonerFlash') {
    [s1, s2] = [s2, s1];
  }
  return [s1, s2];
}

export const SkillCappedModal: React.FC<SkillCappedModalProps> = ({
  selectedChampion,
  gameData,
  flashKey,
  language,
  existingPagesCountForChamp,
  onImportGuides,
  onClose,
  t,
}) => {
  const tooltip = useTooltip();
  const [urlInput, setUrlInput] = useState('');
  const [guide, setGuide] = useState<SkillCappedGuide | null>(null);
  const [loading, setLoading] = useState(false);
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState('');

  const [includeRunes, setIncludeRunes] = useState(true);
  const [includeItems, setIncludeItems] = useState(true);
  const [markPrimary, setMarkPrimary] = useState(existingPagesCountForChamp === 0);
  const [translateBlocks, setTranslateBlocks] = useState(language === 'es_ES');

  const runeById = useMemo(() => {
    const m = new Map<number, Rune>();
    for (const tr of gameData.runeTrees) {
      for (const slot of tr.slots) {
        for (const ru of slot.runes) m.set(ru.id, ru);
      }
    }
    return m;
  }, [gameData.runeTrees]);

  const treeById = useMemo(() => {
    const m = new Map<number, (typeof gameData.runeTrees)[number]>();
    for (const tr of gameData.runeTrees) m.set(tr.id, tr);
    return m;
  }, [gameData.runeTrees]);

  const shardById = useMemo(() => {
    const m = new Map<number, StatShard>();
    for (const row of gameData.statShardRows) {
      for (const sh of row.shards) m.set(sh.id, sh);
    }
    return m;
  }, [gameData.statShardRows]);

  const itemById = useMemo(() => {
    const m = new Map<number, Item>();
    for (const it of gameData.items) m.set(it.id, it);
    const fallback: Record<number, number> = {
      3040: 3003,
      3042: 3004,
      3121: 3119,
      2530: 2526,
      3866: 3865,
      3867: 3865,
    };
    for (const [tId, bId] of Object.entries(fallback)) {
      const base = m.get(bId);
      if (base && !m.has(Number(tId))) m.set(Number(tId), base);
    }
    return m;
  }, [gameData.items]);

  const loadGuide = async (champKey: string, role = '', buildId = '') => {
    setLoading(true);
    setError('');
    try {
      const res = await bridge.fetchSkillCappedGuide(champKey, role, buildId);
      setGuide(res);
      setUrlInput(res.url);
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setLoading(false);
    }
  };

  const loadByUrl = async (raw: string) => {
    if (!raw.trim()) return;
    setLoading(true);
    setError('');
    try {
      const res = await bridge.fetchSkillCappedByURL(raw);
      setGuide(res);
      setUrlInput(res.url);
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (selectedChampion) {
      void loadGuide(selectedChampion.key, '', '');
    }
  }, [selectedChampion?.key]);

  const resolvedChamp = useMemo(() => {
    if (!guide) return selectedChampion;
    return (
      gameData.champions.find(
        (c) =>
          c.key.toLowerCase() === guide.championKey.toLowerCase() ||
          c.key.toLowerCase() === guide.championSlug.toLowerCase(),
      ) ?? selectedChampion
    );
  }, [guide, gameData.champions, selectedChampion]);

  const primaryTree = guide ? treeById.get(guide.primaryStyleId) : undefined;
  const subTree = guide ? treeById.get(guide.subStyleId) : undefined;

  const [spell1, spell2] = useMemo(() => {
    if (!guide) return [undefined, undefined];
    return resolveOrderedSpells(guide.spell1Key, guide.spell2Key, gameData.summonerSpells, flashKey);
  }, [guide, gameData.summonerSpells, flashKey]);

  const handleImportCurrent = async () => {
    if (!guide || (!includeRunes && !includeItems)) return;
    setImporting(true);
    try {
      await onImportGuides([guide], {
        includeRunes,
        includeItems,
        markPrimary,
        translateBlocks: language === 'es_ES' && translateBlocks,
      });
      onClose();
    } finally {
      setImporting(false);
    }
  };

  const handleImportAllVariants = async () => {
    if (!guide || guide.builds.length <= 1 || (!includeRunes && !includeItems)) return;
    setImporting(true);
    setError('');
    try {
      const champKey = guide.championKey || resolvedChamp?.key || guide.championSlug;
      const results = await Promise.all(
        guide.builds.map((variant) =>
          variant.id === guide.activeBuildId
            ? Promise.resolve(guide)
            : bridge.fetchSkillCappedGuide(champKey, guide.role, variant.id),
        ),
      );
      await onImportGuides(results, {
        includeRunes,
        includeItems,
        markPrimary,
        translateBlocks: language === 'es_ES' && translateBlocks,
      });
      onClose();
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setImporting(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal-card sc-modal-card" onClick={(e) => e.stopPropagation()}>
        <div className="modal-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 9 }}>
            <Globe size={17} color="#c8aa6e" />
            <h2>{t('importSkillCappedTitle')}</h2>
          </div>
          <button className="win-btn" onClick={onClose} aria-label={t('close')}>
            <X size={16} />
          </button>
        </div>

        <div className="modal-body" style={{ gap: 14 }}>
          {/* Direct URL bar */}
          <div className="sc-url-row">
            <div className="search-box" style={{ flex: 1 }}>
              <Link2 size={13} color="#616e82" />
              <input
                type="text"
                value={urlInput}
                onChange={(e) => setUrlInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    void loadByUrl(urlInput);
                  }
                }}
                placeholder={t('scUrlPlaceholder')}
              />
              {urlInput && (
                <button onClick={() => setUrlInput('')} style={{ color: '#616e82' }}>
                  <X size={13} />
                </button>
              )}
            </div>
            <button
              className="btn btn-secondary"
              disabled={loading || !urlInput.trim()}
              onClick={() => void loadByUrl(urlInput)}
            >
              {t('scLoadUrl')}
            </button>
          </div>

          {/* Role & Variant Controls */}
          {resolvedChamp && (
            <div className="sc-controls-bar">
              <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                <img
                  src={resolvedChamp.iconUrl}
                  alt={resolvedChamp.name}
                  className="sc-champ-icon"
                />
                <div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <span className="sc-champ-name">{resolvedChamp.name}</span>
                    {guide?.patch && <span className="patch-badge">Patch {guide.patch}</span>}
                    {guide?.tier && <span className="sc-tier-badge">Tier {guide.tier}</span>}
                  </div>
                  <div className="sc-role-row">
                    <span className="sc-micro-label">{t('scRoleLabel')}:</span>
                    <div className="segmented">
                      {ALL_ROLES.map((r) => {
                        const hasGuide = guide?.availableRoles.includes(r.slug);
                        const isActive = guide?.role === r.slug;
                        return (
                          <button
                            key={r.slug}
                            className={isActive ? 'active' : ''}
                            disabled={loading}
                            onClick={() => void loadGuide(resolvedChamp.key, r.slug, '')}
                            style={{
                              opacity:
                                guide && guide.availableRoles.length > 0 && !hasGuide && !isActive
                                  ? 0.5
                                  : 1,
                            }}
                          >
                            {r.label}
                          </button>
                        );
                      })}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          )}

          {/* Build Variants */}
          {guide && guide.builds.length > 1 && (
            <div className="sc-variants-row">
              <span className="sc-micro-label">
                <Layers size={11} style={{ verticalAlign: '-1px', marginRight: 4 }} />
                {t('scBuildVariants')}:
              </span>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                {guide.builds.map((variant) => (
                  <button
                    key={variant.id}
                    className={`page-pill ${variant.id === guide.activeBuildId ? 'active' : ''}`}
                    disabled={loading}
                    onClick={() =>
                      void loadGuide(
                        guide.championKey || resolvedChamp?.key || guide.championSlug,
                        guide.role,
                        variant.id,
                      )
                    }
                  >
                    <Sparkles size={12} color="#c8aa6e" />
                    <span>{variant.label}</span>
                  </button>
                ))}
              </div>
            </div>
          )}

          {/* Error / Loading / Preview */}
          {error && (
            <div className="sc-error-box">
              <AlertCircle size={15} />
              <span>{error}</span>
            </div>
          )}

          {loading ? (
            <div className="sc-loading-box">
              <div className="loading-spinner" />
              <span>{t('scLoading')}</span>
            </div>
          ) : !guide ? (
            <div className="sc-empty-box">{t('scEmptyHint')}</div>
          ) : (
            <div className="sc-preview-grid">
              {/* Runes & Spells Preview */}
              <div className="sc-preview-card">
                <div className="sc-preview-title">
                  <Sparkles size={13} color="#c8aa6e" />
                  <span>{t('scPreviewRunes')}</span>
                  <span className="sc-preview-sub">{guide.activeBuildName}</span>
                </div>

                <div className="sc-runes-strip">
                  {/* Primary */}
                  <div className="sc-rune-group">
                    {primaryTree && (
                      <img
                        src={primaryTree.iconUrl}
                        alt={primaryTree.name}
                        className="sc-tree-icon"
                        title={primaryTree.name}
                      />
                    )}
                    {guide.selectedPerkIds.slice(0, 4).map((id, idx) => {
                      const ru = runeById.get(id);
                      if (!ru) {
                        return (
                          <span key={`p-${idx}`} className="sc-rune-fallback">
                            {id || '?'}
                          </span>
                        );
                      }
                      return (
                        <img
                          key={`p-${idx}`}
                          src={ru.iconUrl}
                          alt={ru.name}
                          className={`sc-rune-icon ${idx === 0 ? 'keystone' : ''}`}
                          onMouseEnter={(e) =>
                            tooltip.show(
                              { title: ru.name, html: ru.longDesc || ru.shortDesc },
                              e,
                            )
                          }
                          onMouseMove={tooltip.move}
                          onMouseLeave={tooltip.hide}
                        />
                      );
                    })}
                  </div>

                  {/* Secondary + Shards */}
                  <div className="sc-rune-group">
                    {subTree && (
                      <img
                        src={subTree.iconUrl}
                        alt={subTree.name}
                        className="sc-tree-icon"
                        title={subTree.name}
                      />
                    )}
                    {guide.selectedPerkIds.slice(4, 6).map((id, idx) => {
                      const ru = runeById.get(id);
                      if (!ru) {
                        return (
                          <span key={`s-${idx}`} className="sc-rune-fallback">
                            {id || '?'}
                          </span>
                        );
                      }
                      return (
                        <img
                          key={`s-${idx}`}
                          src={ru.iconUrl}
                          alt={ru.name}
                          className="sc-rune-icon"
                          onMouseEnter={(e) =>
                            tooltip.show(
                              { title: ru.name, html: ru.longDesc || ru.shortDesc },
                              e,
                            )
                          }
                          onMouseMove={tooltip.move}
                          onMouseLeave={tooltip.hide}
                        />
                      );
                    })}

                    <div className="sc-shards-sep" />

                    {guide.selectedPerkIds.slice(6, 9).map((id, idx) => {
                      const sh = shardById.get(id);
                      if (!sh) return null;
                      return (
                        <img
                          key={`sh-${idx}`}
                          src={sh.iconUrl}
                          alt={sh.name}
                          className="sc-shard-icon"
                          onMouseEnter={(e) =>
                            tooltip.show({ title: sh.name, text: sh.shortDesc }, e)
                          }
                          onMouseMove={tooltip.move}
                          onMouseLeave={tooltip.hide}
                        />
                      );
                    })}
                  </div>

                  {/* Summoner Spells */}
                  {(spell1 || spell2) && (
                    <div className="sc-rune-group">
                      {[
                        { sp: spell1, key: 'D' },
                        { sp: spell2, key: 'F' },
                      ].map(
                        ({ sp, key }) =>
                          sp && (
                            <div
                              key={key}
                              className="sc-spell-chip"
                              onMouseEnter={(e) =>
                                tooltip.show(
                                  { title: sp.name, text: sp.description },
                                  e,
                                )
                              }
                              onMouseMove={tooltip.move}
                              onMouseLeave={tooltip.hide}
                            >
                              <img src={sp.iconUrl} alt={sp.name} />
                              <span className="spell-key-badge">{key}</span>
                            </div>
                          ),
                      )}
                    </div>
                  )}
                </div>
              </div>

              {/* Item Blocks Preview */}
              <div className="sc-preview-card">
                <div className="sc-preview-title">
                  <Package size={13} color="#c8aa6e" />
                  <span>{t('scPreviewItems')}</span>
                </div>

                {guide.itemBlocks.length === 0 ? (
                  <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>
                    {t('scNoItemsInGuide')}
                  </div>
                ) : (
                  <div className="sc-blocks-preview">
                    {guide.itemBlocks.map((blk, bIdx) => (
                      <div key={bIdx} className="sc-block-row">
                        <span className="sc-block-name">
                          {translateBlockTitle(blk.title, language === 'es_ES' && translateBlocks)}
                        </span>
                        <div className="sc-block-items">
                          {blk.items.map((entry, iIdx) => {
                            const it = itemById.get(entry.id);
                            if (!it) return null;
                            return (
                              <div
                                key={`${entry.id}-${iIdx}`}
                                className="sc-item-wrap"
                                onMouseEnter={(e) =>
                                  tooltip.show(
                                    {
                                      title: it.name,
                                      subtitle: `${it.totalGold} ${t('goldUnit')}`,
                                      html: it.description,
                                    },
                                    e,
                                  )
                                }
                                onMouseMove={tooltip.move}
                                onMouseLeave={tooltip.hide}
                              >
                                <img src={it.iconUrl} alt={it.name} className="sc-item-icon" />
                                {entry.count > 1 && (
                                  <span className="item-count-badge">×{entry.count}</span>
                                )}
                              </div>
                            );
                          })}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {/* Import Checkboxes */}
              <div className="sc-options-grid">
                <label className="sc-checkbox">
                  <input
                    type="checkbox"
                    checked={includeRunes}
                    onChange={(e) => setIncludeRunes(e.target.checked)}
                  />
                  <span>{t('scIncludeRunes')}</span>
                </label>

                <label className="sc-checkbox">
                  <input
                    type="checkbox"
                    checked={includeItems}
                    disabled={guide.itemBlocks.length === 0}
                    onChange={(e) => setIncludeItems(e.target.checked)}
                  />
                  <span>{t('scIncludeItems')}</span>
                </label>

                <label className="sc-checkbox">
                  <input
                    type="checkbox"
                    checked={markPrimary}
                    disabled={!includeRunes}
                    onChange={(e) => setMarkPrimary(e.target.checked)}
                  />
                  <span>{t('scMarkPrimary')}</span>
                </label>

                {language === 'es_ES' && (
                  <label className="sc-checkbox">
                    <input
                      type="checkbox"
                      checked={translateBlocks}
                      disabled={!includeItems}
                      onChange={(e) => setTranslateBlocks(e.target.checked)}
                    />
                    <span>{t('scTranslateBlocks')}</span>
                  </label>
                )}
              </div>
            </div>
          )}

          {/* Footer Actions */}
          <div className="sc-modal-footer">
            <button className="btn btn-secondary" onClick={onClose}>
              {t('close')}
            </button>
            <div style={{ display: 'flex', gap: 8 }}>
              {guide && guide.builds.length > 1 && (
                <button
                  className="btn btn-secondary"
                  disabled={loading || importing || (!includeRunes && !includeItems)}
                  onClick={() => void handleImportAllVariants()}
                >
                  <Layers size={13} />
                  {importing
                    ? t('scImporting')
                    : t('scImportAllBtn', { n: guide.builds.length })}
                </button>
              )}
              <button
                className="btn btn-brass"
                disabled={!guide || loading || importing || (!includeRunes && !includeItems)}
                onClick={() => void handleImportCurrent()}
              >
                {importing ? <Check size={14} /> : <CloudDownload size={14} />}
                {importing ? t('scImporting') : t('scImportBtn')}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
