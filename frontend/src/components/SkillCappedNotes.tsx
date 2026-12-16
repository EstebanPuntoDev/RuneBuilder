import React, { useEffect, useMemo, useState } from 'react';
import {
  AlertCircle,
  BookOpen,
  CloudDownload,
  Compass,
  Layers,
  Package,
  RefreshCw,
  Sparkles,
  Swords,
} from 'lucide-react';
import { bridge } from '../api/bridge';
import type {
  Champion,
  GameDataBundle,
  Item,
  Rune,
  SkillCappedGuide,
} from '../types/models';
import type { TranslationKey } from '../i18n/translations';
import { useTooltip } from './Tooltip';
import { translateBlockTitle, type SkillCappedImportOptions } from './SkillCappedModal';

export type NotesSectionFilter = 'all' | 'items' | 'runes' | 'skills' | 'advanced';

interface SkillCappedNotesProps {
  champion?: Champion;
  gameData: GameDataBundle;
  language: 'es_ES' | 'en_US';
  cachedGuide?: SkillCappedGuide;
  existingPagesCountForChamp: number;
  compact?: boolean;
  sectionFilter?: NotesSectionFilter;
  onChangeSectionFilter?: (next: NotesSectionFilter) => void;
  onCacheGuide: (cacheKey: string, guide: SkillCappedGuide) => void;
  onImportGuide: (guides: SkillCappedGuide[], opts: SkillCappedImportOptions) => Promise<void>;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

const ALL_ROLES = [
  { slug: 'top', label: 'Top' },
  { slug: 'jungle', label: 'Jungle' },
  { slug: 'mid', label: 'Mid' },
  { slug: 'adc', label: 'ADC' },
  { slug: 'support', label: 'Support' },
] as const;

const TRANSFORMED_ITEM_FALLBACK: Record<number, number> = {
  3040: 3003,
  3042: 3004,
  3121: 3119,
  2530: 2526,
  3866: 3865,
  3867: 3865,
};

const ITEM_NAME_ALIASES: Record<string, string> = {
  archangels: 'archangelsstaff',
  seraphs: 'archangelsstaff',
  seraphsembrace: 'archangelsstaff',
  mercurytreads: 'mercurystreads',
  merctreads: 'mercurystreads',
  sorcshoes: 'sorcerersshoes',
  sorcs: 'sorcerersshoes',
  bloodlettersconvergence: 'bloodletterscurse',
  roa: 'rodofages',
  ie: 'infinityedge',
  rabadons: 'rabadonsdeathcap',
  deathcap: 'rabadonsdeathcap',
  zhonyas: 'zhonyashourglass',
  bork: 'bladeoftheruinedking',
  botrk: 'bladeoftheruinedking',
  ldr: 'lorddominiksregards',
  rfc: 'rapidfirecannon',
  pd: 'phantomdancer',
  bt: 'bloodthirster',
  ga: 'guardianangel',
  qss: 'quicksilversash',
  mejais: 'mejaissoulstealer',
  banshees: 'bansheesveil',
  morello: 'morellonomicon',
  scorchclaw: 'scorchclawpup',
  zazzaksredspark: 'zazzaksrealmspike',
};

const RUNE_NAME_ALIASES: Record<string, string> = {
  aery: 'summonaery',
  manaflow: 'manaflowband',
  cheap: 'cheapshot',
  pta: 'presstheattack',
  hob: 'hailofblades',
  lt: 'lethaltempo',
  pom: 'presenceofmind',
  conq: 'conqueror',
  elec: 'electrocute',
  tripletonic: 'perfecttiming',
  axiomarcanist: 'nullifyingorb',
  stormraiderssurge: 'phaserush',
};

function normCompact(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]/g, '');
}

interface InlineResolver {
  findItem: (rawName: string) => Item | undefined;
  findRune: (rawName: string) => Rune | undefined;
  tooltip: ReturnType<typeof useTooltip>;
  goldUnit: string;
}

function renderInlineTokens(
  text: string,
  resolver: InlineResolver,
  keyPrefix = 't',
): React.ReactNode[] {
  const tokenRe = /(==[^=]+==|\{\{(?:item|rune):[^}]+\}\}|\[\[[^\]]+\]\]|\*\*[^*]+\*\*)/g;
  const parts = text.split(tokenRe);
  return parts.map((part, idx) => {
    const key = `${keyPrefix}-${idx}`;
    if (part.startsWith('==') && part.endsWith('==')) {
      return (
        <span key={key} className="sc-highlight">
          {renderInlineTokens(part.slice(2, -2), resolver, `${key}-h`)}
        </span>
      );
    }
    if (part.startsWith('{{item:') && part.endsWith('}}')) {
      const rawName = part.slice(7, -2).trim();
      const it = resolver.findItem(rawName);
      if (it) {
        return (
          <span
            key={key}
            className="sc-inline-entity"
            onMouseEnter={(e) =>
              resolver.tooltip.show(
                {
                  title: it.name,
                  subtitle: `${it.totalGold} ${resolver.goldUnit}`,
                  iconUrl: it.iconUrl,
                  html: it.description,
                },
                e,
              )
            }
            onMouseMove={resolver.tooltip.move}
            onMouseLeave={resolver.tooltip.hide}
          >
            <img src={it.iconUrl} alt={it.name} className="sc-inline-item-icon" />
          </span>
        );
      }
      return (
        <strong key={key} className="sc-inline-strong">
          {rawName}
        </strong>
      );
    }
    if (part.startsWith('{{rune:') && part.endsWith('}}')) {
      const rawName = part.slice(7, -2).trim();
      const ru = resolver.findRune(rawName);
      if (ru) {
        return (
          <span
            key={key}
            className="sc-inline-entity rune"
            onMouseEnter={(e) =>
              resolver.tooltip.show(
                {
                  title: ru.name,
                  iconUrl: ru.iconUrl,
                  html: ru.longDesc || ru.shortDesc,
                },
                e,
              )
            }
            onMouseMove={resolver.tooltip.move}
            onMouseLeave={resolver.tooltip.hide}
          >
            <img src={ru.iconUrl} alt={ru.name} className="sc-inline-rune-icon" />
          </span>
        );
      }
      return (
        <strong key={key} className="sc-inline-strong">
          {rawName}
        </strong>
      );
    }
    if (part.startsWith('[[') && part.endsWith(']]')) {
      return (
        <kbd key={key} className="sc-key-pill">
          {part.slice(2, -2)}
        </kbd>
      );
    }
    if (part.startsWith('**') && part.endsWith('**')) {
      return (
        <strong key={key} className="sc-inline-strong">
          {part.slice(2, -2)}
        </strong>
      );
    }
    return <React.Fragment key={key}>{part}</React.Fragment>;
  });
}

const RichNoteBody: React.FC<{ text: string; resolver: InlineResolver }> = ({ text, resolver }) => {
  const blocks = useMemo(() => {
    const lines = text.split('\n');
    const out: Array<{ kind: 'p'; text: string } | { kind: 'ul'; items: string[] }> = [];
    let currentList: string[] = [];

    const flushList = () => {
      if (currentList.length > 0) {
        out.push({ kind: 'ul', items: currentList });
        currentList = [];
      }
    };

    for (const rawLine of lines) {
      const line = rawLine.trim();
      if (!line) {
        flushList();
        continue;
      }
      if (line.startsWith('* ') || line.startsWith('• ') || line.startsWith('- ')) {
        currentList.push(line.slice(2).trim());
      } else {
        flushList();
        out.push({ kind: 'p', text: line });
      }
    }
    flushList();
    return out;
  }, [text]);

  return (
    <div className="sc-note-body">
      {blocks.map((blk, idx) =>
        blk.kind === 'ul' ? (
          <ul key={idx} className="sc-note-list">
            {blk.items.map((item, i) => (
              <li key={i}>{renderInlineTokens(item, resolver, `li-${idx}-${i}`)}</li>
            ))}
          </ul>
        ) : (
          <p key={idx}>{renderInlineTokens(blk.text, resolver, `p-${idx}`)}</p>
        ),
      )}
    </div>
  );
};

export const SkillCappedNotes: React.FC<SkillCappedNotesProps> = ({
  champion,
  gameData,
  language,
  cachedGuide,
  existingPagesCountForChamp,
  compact = false,
  sectionFilter: controlledFilter,
  onChangeSectionFilter,
  onCacheGuide,
  onImportGuide,
  t,
}) => {
  const tooltip = useTooltip();
  const [guide, setGuide] = useState<SkillCappedGuide | null>(cachedGuide ?? null);
  const [loading, setLoading] = useState(false);
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState('');
  const [localFilter, setLocalFilter] = useState<NotesSectionFilter>('all');

  const sectionFilter = controlledFilter ?? localFilter;
  const setSectionFilter = (next: NotesSectionFilter) => {
    setLocalFilter(next);
    onChangeSectionFilter?.(next);
  };

  const runeById = useMemo(() => {
    const m = new Map<number, Rune>();
    for (const tr of gameData.runeTrees) {
      for (const slot of tr.slots) {
        for (const ru of slot.runes) m.set(ru.id, ru);
      }
    }
    return m;
  }, [gameData.runeTrees]);

  const itemById = useMemo(() => {
    const m = new Map<number, Item>();
    for (const it of gameData.items) m.set(it.id, it);
    for (const [tId, bId] of Object.entries(TRANSFORMED_ITEM_FALLBACK)) {
      const base = m.get(bId);
      if (base && !m.has(Number(tId))) m.set(Number(tId), base);
    }
    return m;
  }, [gameData.items]);

  const itemLookup = useMemo(() => {
    const exact = new Map<string, Item>();
    const entries: Array<{ key: string; item: Item }> = [];
    for (const it of gameData.items) {
      const candidates = [it.name, ...(it.altNames ?? [])];
      for (const c of candidates) {
        const k = normCompact(c);
        if (!k) continue;
        if (!exact.has(k)) exact.set(k, it);
        entries.push({ key: k, item: it });
      }
    }
    return (rawName: string): Item | undefined => {
      const norm = normCompact(rawName);
      if (!norm) return undefined;
      const aliased = ITEM_NAME_ALIASES[norm] ?? norm;
      const direct = exact.get(aliased) ?? exact.get(norm);
      if (direct) return direct;
      if (aliased.length >= 4) {
        const prefix = entries.find((e) => e.key.startsWith(aliased));
        if (prefix) return prefix.item;
      }
      return undefined;
    };
  }, [gameData.items]);

  const runeLookup = useMemo(() => {
    const exact = new Map<string, Rune>();
    for (const tr of gameData.runeTrees) {
      for (const slot of tr.slots) {
        for (const ru of slot.runes) {
          const kName = normCompact(ru.name);
          const kAlt = ru.altName ? normCompact(ru.altName) : '';
          const kKey = normCompact(ru.key);
          if (kName && !exact.has(kName)) exact.set(kName, ru);
          if (kAlt && !exact.has(kAlt)) exact.set(kAlt, ru);
          if (kKey && !exact.has(kKey)) exact.set(kKey, ru);
        }
      }
    }
    return (rawName: string): Rune | undefined => {
      const norm = normCompact(rawName);
      if (!norm) return undefined;
      const aliased = RUNE_NAME_ALIASES[norm] ?? norm;
      return exact.get(norm) ?? exact.get(aliased);
    };
  }, [gameData.runeTrees]);

  const inlineResolver = useMemo<InlineResolver>(
    () => ({
      findItem: itemLookup,
      findRune: runeLookup,
      tooltip,
      goldUnit: t('goldUnit'),
    }),
    [itemLookup, runeLookup, tooltip, t],
  );

  const fetchGuide = async (champKey: string, role = '', buildId = '') => {
    setLoading(true);
    setError('');
    try {
      const res = await bridge.fetchSkillCappedGuide(champKey, role, buildId);
      setGuide(res);
      onCacheGuide(champKey.toLowerCase(), res);
    } catch (err: any) {
      setError(err?.message || String(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!champion) {
      setGuide(null);
      setError('');
      return;
    }
    if (
      cachedGuide &&
      (cachedGuide.championKey.toLowerCase() === champion.key.toLowerCase() ||
        cachedGuide.championSlug.toLowerCase() === champion.key.toLowerCase())
    ) {
      setGuide(cachedGuide);
      setError('');
      return;
    }
    setGuide(null);
    void fetchGuide(champion.key, '', '');
  }, [champion?.key]);

  if (!champion) {
    return (
      <div className="empty-forge">
        <div className="empty-forge-crest">
          <Compass size={26} />
        </div>
        <h3>{t('scNotesTitle')}</h3>
        <p>{t('scNotesSelectChamp')}</p>
      </div>
    );
  }

  const hasAnyNotes = Boolean(
    guide &&
      ((guide.itemNotes?.length ?? 0) > 0 ||
        (guide.runeNotes?.length ?? 0) > 0 ||
        (guide.advancedNotes?.length ?? 0) > 0 ||
        guide.skillGuide),
  );

  const handleQuickImport = async () => {
    if (!guide) return;
    setImporting(true);
    try {
      await onImportGuide([guide], {
        includeRunes: true,
        includeItems: guide.itemBlocks.length > 0,
        markPrimary: existingPagesCountForChamp === 0,
        translateBlocks: language === 'es_ES',
      });
    } finally {
      setImporting(false);
    }
  };

  return (
    <div className={`sc-notes-shell ${compact ? 'compact' : ''}`}>
      {/* Top Bar: Role + Variants + Refresh + Quick Import */}
      <div className="forge-meta-bar sc-notes-toolbar">
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
          <div className="segmented">
            {ALL_ROLES.map((r) => {
              const hasRole = guide?.availableRoles.includes(r.slug);
              const isActive = guide?.role === r.slug;
              return (
                <button
                  key={r.slug}
                  className={isActive ? 'active' : ''}
                  disabled={loading}
                  onClick={() => void fetchGuide(champion.key, r.slug, '')}
                  style={{
                    opacity:
                      guide && guide.availableRoles.length > 0 && !hasRole && !isActive ? 0.45 : 1,
                  }}
                >
                  {r.label}
                </button>
              );
            })}
          </div>

          {guide?.patch && <span className="patch-badge">Patch {guide.patch}</span>}
          {guide?.tier && <span className="sc-tier-badge">Tier {guide.tier}</span>}
        </div>

        {!compact && (
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <button
              className="btn btn-secondary"
              disabled={loading}
              onClick={() => void fetchGuide(champion.key, guide?.role ?? '', guide?.activeBuildId ?? '')}
              title={t('scRefreshNotes')}
            >
              <RefreshCw size={13} />
              {t('scRefreshNotes')}
            </button>
            {guide && (
              <button
                className="btn btn-brass"
                disabled={loading || importing}
                onClick={() => void handleQuickImport()}
              >
                <CloudDownload size={13} />
                {importing ? t('scImporting') : t('scImportFromNotes')}
              </button>
            )}
          </div>
        )}
      </div>

      {/* Build Variants + Section Filter */}
      {guide && (
        <div className="sc-notes-subbar">
          {guide.builds.length > 1 && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
              <span className="sc-micro-label">
                <Layers size={11} style={{ verticalAlign: '-1px', marginRight: 4 }} />
                {t('scBuildVariants')}:
              </span>
              {guide.builds.map((variant) => (
                <button
                  key={variant.id}
                  className={`page-pill ${variant.id === guide.activeBuildId ? 'active' : ''}`}
                  disabled={loading}
                  onClick={() => void fetchGuide(champion.key, guide.role, variant.id)}
                >
                  <Sparkles size={12} color="#c8aa6e" />
                  <span>{variant.label}</span>
                </button>
              ))}
            </div>
          )}

          <div className="segmented" style={{ marginLeft: 'auto' }}>
            {(
              [
                ['all', t('filterAll')],
                ['items', t('scNotesSectionItems')],
                ['runes', t('scNotesSectionRunes')],
                ['skills', t('scSkillPriority')],
                ['advanced', 'Pro'],
              ] as [NotesSectionFilter, string][]
            ).map(([key, label]) => (
              <button
                key={key}
                className={sectionFilter === key ? 'active' : ''}
                onClick={() => setSectionFilter(key)}
              >
                {label}
              </button>
            ))}
          </div>
        </div>
      )}

      {error && (
        <div className="sc-error-box">
          <AlertCircle size={15} />
          <span>{error}</span>
        </div>
      )}

      {loading ? (
        <div className="sc-loading-box" style={{ minHeight: 240 }}>
          <div className="loading-spinner" />
          <span>{t('scLoading')}</span>
        </div>
      ) : !guide || !hasAnyNotes ? (
        <div className="empty-forge">
          <div className="empty-forge-crest">
            <BookOpen size={26} />
          </div>
          <h3>{t('scNotesTitle')}</h3>
          <p>{t('scNotesEmpty')}</p>
        </div>
      ) : (
        <div className="sc-notes-sections">
          {/* 1. Skill Order & Combos */}
          {guide.skillGuide && (sectionFilter === 'all' || sectionFilter === 'skills') && (
            <section className="sc-notes-section">
              <div className="sc-notes-section-header">
                <Swords size={14} color="#c8aa6e" />
                <h3>{t('scNotesSectionSkills')}</h3>
                {guide.skillGuide.priority.length > 0 && (
                  <div className="sc-priority-chain">
                    <span className="sc-micro-label">{t('scSkillPriority')}:</span>
                    {guide.skillGuide.priority.map((sp, i) => (
                      <React.Fragment key={`${sp}-${i}`}>
                        {i > 0 && <span className="sc-priority-sep">›</span>}
                        <kbd className={`sc-skill-key key-${sp.toLowerCase()}`}>{sp}</kbd>
                      </React.Fragment>
                    ))}
                  </div>
                )}
              </div>

              {guide.skillGuide.order.length > 0 && (
                <div className="sc-skill-order-strip">
                  {guide.skillGuide.order.slice(0, 18).map((sp, idx) => (
                    <div key={idx} className="sc-skill-level-cell">
                      <span className="sc-skill-lvl">{idx + 1}</span>
                      <kbd className={`sc-skill-key small key-${sp.toLowerCase()}`}>{sp}</kbd>
                    </div>
                  ))}
                </div>
              )}

              {guide.skillGuide.insights.length > 0 && (
                <div className="sc-notes-cards-grid">
                  {guide.skillGuide.insights.map((ins, idx) => (
                    <article key={idx} className="sc-note-card">
                      <div className="sc-note-card-head">
                        {ins.level > 0 && (
                          <span className="sc-level-badge">
                            {t('scLevelLabel', { n: ins.level })}
                          </span>
                        )}
                        {ins.spell && (
                          <kbd className={`sc-skill-key small key-${ins.spell.toLowerCase()}`}>
                            {ins.spell}
                          </kbd>
                        )}
                        <h4>{ins.title || t('scLevelLabel', { n: ins.level })}</h4>
                      </div>
                      <RichNoteBody text={ins.text} resolver={inlineResolver} />
                    </article>
                  ))}
                </div>
              )}
            </section>
          )}

          {/* 2. Item Notes */}
          {guide.itemNotes.length > 0 &&
            (sectionFilter === 'all' || sectionFilter === 'items') && (
              <section className="sc-notes-section">
                <div className="sc-notes-section-header">
                  <Package size={14} color="#c8aa6e" />
                  <h3>{t('scNotesSectionItems')}</h3>
                </div>
                <div className="sc-notes-cards-grid">
                  {guide.itemNotes.map((note, idx) => (
                    <article key={idx} className="sc-note-card">
                      <div className="sc-note-card-head">
                        <div style={{ flex: 1, minWidth: 0 }}>
                          <div className="sc-note-eyebrow">
                            {translateBlockTitle(note.section, language === 'es_ES')}
                          </div>
                          <h4>{note.title}</h4>
                        </div>
                        {note.itemIds.length > 0 && (
                          <div className="sc-note-icons-row">
                            {note.itemIds.map((id, iIdx) => {
                              const it = itemById.get(id);
                              if (!it) return null;
                              return (
                                <img
                                  key={`${id}-${iIdx}`}
                                  src={it.iconUrl}
                                  alt={it.name}
                                  className="sc-note-item-icon"
                                  onMouseEnter={(e) =>
                                    tooltip.show(
                                      {
                                        title: it.name,
                                        subtitle: `${it.totalGold} ${t('goldUnit')}`,
                                        iconUrl: it.iconUrl,
                                        html: it.description,
                                      },
                                      e,
                                    )
                                  }
                                  onMouseMove={tooltip.move}
                                  onMouseLeave={tooltip.hide}
                                />
                              );
                            })}
                          </div>
                        )}
                      </div>
                      <RichNoteBody text={note.text} resolver={inlineResolver} />
                    </article>
                  ))}
                </div>
              </section>
            )}

          {/* 3. Rune Notes */}
          {guide.runeNotes.length > 0 &&
            (sectionFilter === 'all' || sectionFilter === 'runes') && (
              <section className="sc-notes-section">
                <div className="sc-notes-section-header">
                  <Sparkles size={14} color="#c8aa6e" />
                  <h3>{t('scNotesSectionRunes')}</h3>
                </div>
                <div className="sc-notes-cards-grid">
                  {guide.runeNotes.map((note, idx) => {
                    const r1 = runeById.get(note.runeId);
                    const r2 = note.runeId2 ? runeById.get(note.runeId2) : undefined;
                    return (
                      <article key={idx} className="sc-note-card">
                        <div className="sc-note-card-head">
                          <div className="sc-note-icons-row">
                            {[r1, r2].map(
                              (ru, rIdx) =>
                                ru && (
                                  <img
                                    key={rIdx}
                                    src={ru.iconUrl}
                                    alt={ru.name}
                                    className="sc-rune-icon"
                                    onMouseEnter={(e) =>
                                      tooltip.show(
                                        {
                                          title: ru.name,
                                          iconUrl: ru.iconUrl,
                                          html: ru.longDesc || ru.shortDesc,
                                        },
                                        e,
                                      )
                                    }
                                    onMouseMove={tooltip.move}
                                    onMouseLeave={tooltip.hide}
                                  />
                                ),
                            )}
                          </div>
                          <div style={{ flex: 1, minWidth: 0 }}>
                            {note.tree && <div className="sc-note-eyebrow">{note.tree}</div>}
                            <h4>{note.title}</h4>
                          </div>
                        </div>
                        <RichNoteBody text={note.text} resolver={inlineResolver} />
                      </article>
                    );
                  })}
                </div>
              </section>
            )}

          {/* 4. Advanced / Situational Analysis */}
          {guide.advancedNotes.length > 0 &&
            (sectionFilter === 'all' || sectionFilter === 'advanced') && (
              <section className="sc-notes-section">
                <div className="sc-notes-section-header">
                  <BookOpen size={14} color="#c8aa6e" />
                  <h3>{t('scNotesSectionAdvanced')}</h3>
                </div>
                <div className="sc-notes-cards-grid single-col">
                  {guide.advancedNotes.map((note, idx) => (
                    <article key={idx} className="sc-note-card">
                      <div className="sc-note-card-head">
                        <div style={{ flex: 1, minWidth: 0 }}>
                          {note.section && note.section !== note.title && (
                            <div className="sc-note-eyebrow">{note.section}</div>
                          )}
                          <h4>{note.title}</h4>
                        </div>
                        {note.itemIds.length > 0 && (
                          <div className="sc-note-icons-row">
                            {note.itemIds.slice(0, 7).map((id, iIdx) => {
                              const it = itemById.get(id);
                              if (!it) return null;
                              return (
                                <img
                                  key={`${id}-${iIdx}`}
                                  src={it.iconUrl}
                                  alt={it.name}
                                  className="sc-note-item-icon"
                                  onMouseEnter={(e) =>
                                    tooltip.show(
                                      {
                                        title: it.name,
                                        subtitle: `${it.totalGold} ${t('goldUnit')}`,
                                        iconUrl: it.iconUrl,
                                        html: it.description,
                                      },
                                      e,
                                    )
                                  }
                                  onMouseMove={tooltip.move}
                                  onMouseLeave={tooltip.hide}
                                />
                              );
                            })}
                          </div>
                        )}
                      </div>
                      <RichNoteBody text={note.text} resolver={inlineResolver} />
                    </article>
                  ))}
                </div>
              </section>
            )}
        </div>
      )}
    </div>
  );
};
