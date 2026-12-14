import React, { useEffect, useMemo, useState } from 'react';
import {
  Check,
  Copy,
  Link2,
  Plus,
  Save,
  Sparkles,
  Star,
  Trash2,
  Upload,
  X,
} from 'lucide-react';
import type {
  ItemSet,
  RunePage,
  RuneTree,
  StatShardRow,
  SummonerSpell,
} from '../types/models';
import { SUGGESTED_TAGS, type TranslationKey } from '../i18n/translations';
import { useTooltip } from './Tooltip';

interface RuneForgeProps {
  page: RunePage;
  dirty: boolean;
  runeTrees: RuneTree[];
  statShardRows: StatShardRow[];
  summonerSpells: SummonerSpell[];
  availableItemSets: ItemSet[];
  flashKey: 'D' | 'F';
  lcuConnected: boolean;
  importing: boolean;
  onChange: (updated: RunePage) => void;
  onSave: (page: RunePage) => Promise<void>;
  onDuplicate: (page: RunePage) => void;
  onDelete: (id: string) => void;
  onImportToLol: (page: RunePage) => Promise<void>;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

function getRowOfRune(tree: RuneTree | undefined, runeId: number): number {
  if (!tree || !runeId) return -1;
  for (let r = 1; r < tree.slots.length; r++) {
    if (tree.slots[r].runes.some((ru) => ru.id === runeId)) {
      return r;
    }
  }
  return -1;
}

export const RuneForge: React.FC<RuneForgeProps> = ({
  page,
  dirty,
  runeTrees,
  statShardRows,
  summonerSpells,
  availableItemSets,
  flashKey,
  lcuConnected,
  importing,
  onChange,
  onSave,
  onDuplicate,
  onDelete,
  onImportToLol,
  t,
}) => {
  const tooltip = useTooltip();
  const [tagInput, setTagInput] = useState('');
  const [openSpellSlot, setOpenSpellSlot] = useState<1 | 2 | null>(null);

  // Track which secondary row was selected most recently for authentic LoL FIFO swap
  const [secondaryRowOrder, setSecondaryRowOrder] = useState<number[]>([]);

  const primaryTree = useMemo(
    () => runeTrees.find((tr) => tr.id === page.primaryStyleId) ?? runeTrees[0],
    [runeTrees, page.primaryStyleId],
  );
  const secondaryTree = useMemo(
    () =>
      runeTrees.find((tr) => tr.id === page.subStyleId && tr.id !== primaryTree?.id) ??
      runeTrees.find((tr) => tr.id !== primaryTree?.id) ??
      runeTrees[1],
    [runeTrees, page.subStyleId, primaryTree],
  );

  // Sync secondaryRowOrder whenever switching to a different page
  useEffect(() => {
    setOpenSpellSlot(null);
    const r1 = getRowOfRune(secondaryTree, page.selectedPerkIds[4]);
    const r2 = getRowOfRune(secondaryTree, page.selectedPerkIds[5]);
    const rows: number[] = [];
    if (r1 > 0) rows.push(r1);
    if (r2 > 0 && r2 !== r1) rows.push(r2);
    setSecondaryRowOrder(rows);
  }, [page.id]);

  const perks = useMemo(() => {
    const arr = new Array<number>(9).fill(0);
    for (let i = 0; i < 9; i++) {
      arr[i] = page.selectedPerkIds?.[i] ?? 0;
    }
    return arr;
  }, [page.selectedPerkIds]);

  const missingCount = perks.filter((id) => !id || id <= 0).length;
  const isComplete = missingCount === 0 && page.primaryStyleId > 0 && page.subStyleId > 0;

  const updatePage = (patch: Partial<RunePage>) => {
    onChange({ ...page, ...patch });
  };

  const handleSelectPrimaryTree = (treeId: number) => {
    if (treeId === page.primaryStyleId) return;
    const nextTree = runeTrees.find((tr) => tr.id === treeId);
    if (!nextTree) return;

    const nextPerks = [...perks];
    // Default select first rune of each primary tier so changing tree feels instant & alive
    for (let slot = 0; slot < 4; slot++) {
      nextPerks[slot] = nextTree.slots[slot]?.runes[0]?.id ?? 0;
    }

    let nextSubId = page.subStyleId;
    if (nextSubId === treeId) {
      const alt = runeTrees.find((tr) => tr.id !== treeId);
      nextSubId = alt?.id ?? 0;
      nextPerks[4] = alt?.slots[1]?.runes[0]?.id ?? 0;
      nextPerks[5] = alt?.slots[2]?.runes[0]?.id ?? 0;
      setSecondaryRowOrder([1, 2]);
    }

    updatePage({
      primaryStyleId: treeId,
      subStyleId: nextSubId,
      selectedPerkIds: nextPerks,
    });
  };

  const handleSelectSecondaryTree = (treeId: number) => {
    if (treeId === page.primaryStyleId || treeId === page.subStyleId) return;
    const nextSub = runeTrees.find((tr) => tr.id === treeId);
    if (!nextSub) return;

    const nextPerks = [...perks];
    nextPerks[4] = nextSub.slots[1]?.runes[0]?.id ?? 0;
    nextPerks[5] = nextSub.slots[2]?.runes[0]?.id ?? 0;
    setSecondaryRowOrder([1, 2]);

    updatePage({
      subStyleId: treeId,
      selectedPerkIds: nextPerks,
    });
  };

  const handlePickPrimaryRune = (slotIdx: number, runeId: number) => {
    const nextPerks = [...perks];
    nextPerks[slotIdx] = runeId;
    updatePage({ selectedPerkIds: nextPerks });
  };

  // Authentic League Client FIFO 2-slot secondary rune picker
  const handlePickSecondaryRune = (rowIdx: number, runeId: number) => {
    const nextPerks = [...perks];
    const row1 = getRowOfRune(secondaryTree, nextPerks[4]);
    const row2 = getRowOfRune(secondaryTree, nextPerks[5]);

    if (row1 === rowIdx) {
      nextPerks[4] = runeId;
      setSecondaryRowOrder([row2 > 0 ? row2 : -1, rowIdx].filter((r) => r > 0));
    } else if (row2 === rowIdx) {
      nextPerks[5] = runeId;
      setSecondaryRowOrder([row1 > 0 ? row1 : -1, rowIdx].filter((r) => r > 0));
    } else if (row1 === -1) {
      nextPerks[4] = runeId;
      setSecondaryRowOrder([row2 > 0 ? row2 : -1, rowIdx].filter((r) => r > 0));
    } else if (row2 === -1) {
      nextPerks[5] = runeId;
      setSecondaryRowOrder([row1, rowIdx]);
    } else {
      // Both slots filled on different rows -> drop oldest row
      const oldestRow = secondaryRowOrder[0] ?? row1;
      if (oldestRow === row1) {
        nextPerks[4] = nextPerks[5];
        nextPerks[5] = runeId;
        setSecondaryRowOrder([row2, rowIdx]);
      } else {
        nextPerks[5] = runeId;
        setSecondaryRowOrder([row1, rowIdx]);
      }
    }

    updatePage({ selectedPerkIds: nextPerks });
  };

  const handlePickShard = (rowIdx: number, shardId: number) => {
    const nextPerks = [...perks];
    nextPerks[6 + rowIdx] = shardId;
    updatePage({ selectedPerkIds: nextPerks });
  };

  const handlePickSpell = (slot: 1 | 2, spellId: number) => {
    let s1 = page.spell1Id;
    let s2 = page.spell2Id;
    if (slot === 1) {
      if (s2 === spellId) s2 = s1;
      s1 = spellId;
    } else {
      if (s1 === spellId) s1 = s2;
      s2 = spellId;
    }
    updatePage({ spell1Id: s1, spell2Id: s2 });
    setOpenSpellSlot(null);
  };

  const handleAddTag = (raw: string) => {
    const clean = raw.trim();
    if (!clean || page.tags.includes(clean)) return;
    updatePage({ tags: [...page.tags, clean] });
    setTagInput('');
  };

  const handleRemoveTag = (tag: string) => {
    updatePage({ tags: page.tags.filter((x) => x !== tag) });
  };

  const filteredSpells = useMemo(() => {
    if (page.mode === 'SR') return summonerSpells.filter((s) => s.isSr);
    if (page.mode === 'ARAM') return summonerSpells.filter((s) => s.isAram);
    return summonerSpells;
  }, [summonerSpells, page.mode]);

  const spell1 = summonerSpells.find((s) => s.id === page.spell1Id);
  const spell2 = summonerSpells.find((s) => s.id === page.spell2Id);

  const selectedKeystone = primaryTree?.slots[0]?.runes.find((r) => r.id === perks[0]);
  const treeAccent = primaryTree?.accentColor ?? '#C8AA6E';
  const secondaryAccent = secondaryTree?.accentColor ?? '#C8AA6E';

  const handleSaveClick = async () => {
    await onSave(page);
  };

  const handleImportClick = async () => {
    if (dirty) {
      await onSave(page);
    }
    await onImportToLol(page);
  };

  const suggestedTags = SUGGESTED_TAGS[t('modeSR') === 'Grieta' ? 'es_ES' : 'en_US'];

  return (
    <div
      className="forge-wrapper"
      style={
        {
          '--tree-accent': treeAccent,
          '--tree-accent-20': `${treeAccent}33`,
          '--tree-accent-10': `${treeAccent}1a`,
        } as React.CSSProperties
      }
    >
      {/* Top Meta & Primary Actions Bar */}
      <div className="forge-meta-bar">
        <input
          className="forge-title-input"
          value={page.name}
          onChange={(e) => updatePage({ name: e.target.value })}
          placeholder={t('pageNamePlaceholder')}
        />

        <div className="forge-meta-controls">
          <div className="segmented" title={t('modeLabel')}>
            {(['SR', 'ARAM', 'ALL'] as const).map((m) => (
              <button
                key={m}
                className={page.mode === m ? 'active' : ''}
                onClick={() => updatePage({ mode: m })}
              >
                {m === 'SR' ? t('modeSR') : m === 'ARAM' ? t('modeARAM') : t('modeALL')}
              </button>
            ))}
          </div>

          <span className={`validation-badge ${isComplete ? 'ready' : 'missing'}`}>
            {isComplete ? <Check size={12} /> : <Sparkles size={12} />}
            {isComplete ? t('completeRunes') : t('incompleteRunes', { n: missingCount })}
          </span>

          {page.championId > 0 && (
            <button
              className={`btn ${page.isPrimary ? 'btn-brass' : 'btn-secondary'}`}
              onClick={() => updatePage({ isPrimary: !page.isPrimary })}
              title={t('primaryTooltip')}
            >
              <Star size={13} fill={page.isPrimary ? 'currentColor' : 'none'} />
              {t('markPrimary')}
            </button>
          )}

          <button
            className={`btn btn-secondary ${dirty ? 'btn-save-dirty' : ''}`}
            onClick={handleSaveClick}
          >
            <Save size={13} />
            {dirty ? t('save') : t('saved')}
          </button>

          <button
            className="btn btn-secondary btn-icon"
            onClick={() => onDuplicate(page)}
            title={t('duplicate')}
          >
            <Copy size={13} />
          </button>

          <button
            className="btn btn-danger btn-icon"
            onClick={() => onDelete(page.id)}
            title={t('delete')}
          >
            <Trash2 size={13} />
          </button>

          <button
            className="btn btn-brass"
            disabled={!isComplete || !lcuConnected || importing}
            onClick={handleImportClick}
            title={!lcuConnected ? t('waitingClient') : t('importToLol')}
          >
            <Upload size={14} />
            {importing ? t('importing') : t('importToLol')}
          </button>
        </div>
      </div>

      {/* Main 2-Column Tactile Rune Board */}
      <div className="rune-board">
        {/* Left: Primary Rune Tree */}
        <section className="rune-panel primary-panel">
          <div className="panel-heading-row">
            <span className="panel-eyebrow">{t('primaryTree')}</span>
            <span className="panel-tree-name">{primaryTree?.name}</span>
          </div>

          <div className="tree-selector">
            {runeTrees.map((tree) => (
              <button
                key={tree.id}
                className={`tree-btn ${tree.id === primaryTree?.id ? 'active' : ''}`}
                style={{ '--btn-accent': tree.accentColor } as React.CSSProperties}
                onClick={() => handleSelectPrimaryTree(tree.id)}
                onMouseEnter={(e) => tooltip.show({ title: tree.name }, e)}
                onMouseMove={tooltip.move}
                onMouseLeave={tooltip.hide}
              >
                <img src={tree.iconUrl} alt={tree.name} />
              </button>
            ))}
          </div>

          {primaryTree && (
            <div className="rune-tiers">
              {primaryTree.slots.map((slot, slotIdx) => (
                <div
                  key={slotIdx}
                  className={`rune-row ${slotIdx === 0 ? 'keystone-row' : ''}`}
                >
                  {slot.runes.map((rune) => {
                    const selected = perks[slotIdx] === rune.id;
                    return (
                      <button
                        key={rune.id}
                        className={`rune-node ${slotIdx === 0 ? 'keystone' : 'minor'} ${
                          selected ? 'selected' : ''
                        }`}
                        style={{ '--node-accent': treeAccent } as React.CSSProperties}
                        onClick={() => handlePickPrimaryRune(slotIdx, rune.id)}
                        onMouseEnter={(e) =>
                          tooltip.show(
                            {
                              title: rune.name,
                              subtitle: slotIdx === 0 ? t('keystone') : primaryTree.name,
                              html: rune.longDesc || rune.shortDesc,
                            },
                            e,
                          )
                        }
                        onMouseMove={tooltip.move}
                        onMouseLeave={tooltip.hide}
                      >
                        <img src={rune.iconUrl} alt={rune.name} />
                      </button>
                    );
                  })}
                </div>
              ))}
            </div>
          )}

          <div className="keystone-caption">{selectedKeystone?.name ?? ''}</div>
        </section>

        {/* Right: Secondary Tree + Stat Shards + Summoner Spells */}
        <div className="right-forge-col">
          <section className="rune-panel">
            <div className="panel-heading-row">
              <span className="panel-eyebrow">{t('secondaryTree')}</span>
              <span className="panel-tree-name" style={{ color: secondaryAccent }}>
                {secondaryTree?.name}
              </span>
            </div>

            <div className="tree-selector">
              {runeTrees
                .filter((tr) => tr.id !== primaryTree?.id)
                .map((tree) => (
                  <button
                    key={tree.id}
                    className={`tree-btn ${tree.id === secondaryTree?.id ? 'active' : ''}`}
                    style={{ '--btn-accent': tree.accentColor } as React.CSSProperties}
                    onClick={() => handleSelectSecondaryTree(tree.id)}
                    onMouseEnter={(e) => tooltip.show({ title: tree.name }, e)}
                    onMouseMove={tooltip.move}
                    onMouseLeave={tooltip.hide}
                  >
                    <img src={tree.iconUrl} alt={tree.name} />
                  </button>
                ))}
            </div>

            {secondaryTree && (
              <div className="rune-tiers">
                {secondaryTree.slots.slice(1).map((slot, idx) => {
                  const rowIdx = idx + 1;
                  return (
                    <div key={rowIdx} className="rune-row">
                      {slot.runes.map((rune) => {
                        const selected = perks[4] === rune.id || perks[5] === rune.id;
                        return (
                          <button
                            key={rune.id}
                            className={`rune-node minor ${selected ? 'selected' : ''}`}
                            style={{ '--node-accent': secondaryAccent } as React.CSSProperties}
                            onClick={() => handlePickSecondaryRune(rowIdx, rune.id)}
                            onMouseEnter={(e) =>
                              tooltip.show(
                                {
                                  title: rune.name,
                                  subtitle: secondaryTree.name,
                                  html: rune.longDesc || rune.shortDesc,
                                },
                                e,
                              )
                            }
                            onMouseMove={tooltip.move}
                            onMouseLeave={tooltip.hide}
                          >
                            <img src={rune.iconUrl} alt={rune.name} />
                          </button>
                        );
                      })}
                    </div>
                  );
                })}
              </div>
            )}
          </section>

          {/* Stat Shards */}
          <section className="shards-panel">
            <div className="panel-heading-row" style={{ marginBottom: 10 }}>
              <span className="panel-eyebrow">{t('statShards')}</span>
            </div>
            <div className="shard-rows">
              {statShardRows.map((row, rowIdx) => {
                const chosenId = perks[6 + rowIdx];
                const chosenShard = row.shards.find((s) => s.id === chosenId);
                return (
                  <div key={rowIdx} className="shard-row">
                    <span className="shard-row-label">{row.rowName}</span>
                    <div className="shard-options">
                      {row.shards.map((sh) => {
                        const selected = chosenId === sh.id;
                        return (
                          <button
                            key={`${rowIdx}-${sh.id}`}
                            className={`shard-node ${selected ? 'selected' : ''}`}
                            onClick={() => handlePickShard(rowIdx, sh.id)}
                            onMouseEnter={(e) =>
                              tooltip.show(
                                {
                                  title: sh.name,
                                  subtitle: row.rowName,
                                  html: sh.shortDesc,
                                },
                                e,
                              )
                            }
                            onMouseMove={tooltip.move}
                            onMouseLeave={tooltip.hide}
                          >
                            <img src={sh.iconUrl} alt={sh.name} />
                          </button>
                        );
                      })}
                    </div>
                    <span className="shard-selected-text">
                      {chosenShard?.name ?? '—'}
                    </span>
                  </div>
                );
              })}
            </div>
          </section>

          {/* Optional Summoner Spells (D / F) */}
          <section className="spells-card">
            <div className="spells-row">
              <div>
                <div className="panel-eyebrow">{t('summonerSpells')}</div>
                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                  {t('spellsOptional')} · {t('flashPreference')} <strong>{flashKey}</strong>
                </div>
              </div>

              <div className="spell-slots">
                <button
                  className={`spell-slot-btn ${openSpellSlot === 1 ? 'open' : ''}`}
                  onClick={() => setOpenSpellSlot(openSpellSlot === 1 ? null : 1)}
                  onMouseEnter={(e) =>
                    spell1 &&
                    tooltip.show(
                      { title: spell1.name, html: spell1.description },
                      e,
                    )
                  }
                  onMouseMove={tooltip.move}
                  onMouseLeave={tooltip.hide}
                >
                  {spell1 ? (
                    <img src={spell1.iconUrl} alt={spell1.name} />
                  ) : (
                    <Plus size={14} color="#616e82" />
                  )}
                  <span className="spell-key-badge">D</span>
                </button>

                <button
                  className={`spell-slot-btn ${openSpellSlot === 2 ? 'open' : ''}`}
                  onClick={() => setOpenSpellSlot(openSpellSlot === 2 ? null : 2)}
                  onMouseEnter={(e) =>
                    spell2 &&
                    tooltip.show(
                      { title: spell2.name, html: spell2.description },
                      e,
                    )
                  }
                  onMouseMove={tooltip.move}
                  onMouseLeave={tooltip.hide}
                >
                  {spell2 ? (
                    <img src={spell2.iconUrl} alt={spell2.name} />
                  ) : (
                    <Plus size={14} color="#616e82" />
                  )}
                  <span className="spell-key-badge">F</span>
                </button>

                {(page.spell1Id > 0 || page.spell2Id > 0) && (
                  <button
                    className="btn btn-secondary btn-icon"
                    style={{ width: 28, height: 28 }}
                    title={t('clearSpells')}
                    onClick={() => {
                      updatePage({ spell1Id: 0, spell2Id: 0 });
                      setOpenSpellSlot(null);
                    }}
                  >
                    <X size={12} />
                  </button>
                )}
              </div>
            </div>

            {openSpellSlot !== null && (
              <div className="spell-picker-grid">
                {filteredSpells.map((sp) => {
                  const isPicked =
                    (openSpellSlot === 1 && page.spell1Id === sp.id) ||
                    (openSpellSlot === 2 && page.spell2Id === sp.id);
                  return (
                    <button
                      key={sp.id}
                      className={`spell-pick-item ${isPicked ? 'selected' : ''}`}
                      onClick={() => handlePickSpell(openSpellSlot, sp.id)}
                      onMouseEnter={(e) =>
                        tooltip.show({ title: sp.name, html: sp.description }, e)
                      }
                      onMouseMove={tooltip.move}
                      onMouseLeave={tooltip.hide}
                    >
                      <img src={sp.iconUrl} alt={sp.name} />
                    </button>
                  );
                })}
              </div>
            )}
          </section>
        </div>
      </div>

      {/* Footer: Linked Item Set + Matchup Tags + Notes */}
      <div className="forge-footer">
        <div className="meta-card">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span className="panel-eyebrow" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
              <Link2 size={12} color="#c8aa6e" />
              {t('linkedBuild')}
            </span>
            <select
              className="select-field"
              style={{ maxWidth: 220, height: 28, fontSize: 11.5 }}
              value={page.linkedItemSetId}
              onChange={(e) => updatePage({ linkedItemSetId: e.target.value })}
            >
              <option value="">{t('noLinkedBuild')}</option>
              {availableItemSets.map((is) => (
                <option key={is.id} value={is.id}>
                  {is.title} ({is.map === 'any' ? t('modeALL') : is.map})
                </option>
              ))}
            </select>
          </div>

          <div style={{ marginTop: 10 }}>
            <div style={{ display: 'flex', gap: 6 }}>
              <input
                className="search-box"
                style={{ flex: 1, height: 28, fontSize: 11.5 }}
                value={tagInput}
                onChange={(e) => setTagInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    handleAddTag(tagInput);
                  }
                }}
                placeholder={t('tagsPlaceholder')}
              />
              <button
                className="btn btn-secondary"
                style={{ height: 28, padding: '0 10px' }}
                onClick={() => handleAddTag(tagInput)}
              >
                <Plus size={12} />
              </button>
            </div>

            <div className="tags-list">
              {page.tags.map((tag) => (
                <span key={tag} className="tag-chip">
                  {tag}
                  <button onClick={() => handleRemoveTag(tag)} style={{ display: 'inline-flex' }}>
                    <X size={10} />
                  </button>
                </span>
              ))}
              {Array.isArray(suggestedTags) &&
                suggestedTags
                  .filter((st) => !page.tags.includes(st))
                  .slice(0, 5)
                  .map((st) => (
                    <button
                      key={st}
                      className="tag-chip suggestion"
                      onClick={() => handleAddTag(st)}
                    >
                      + {st}
                    </button>
                  ))}
            </div>
          </div>
        </div>

        <div className="meta-card">
          <div className="panel-eyebrow">{t('notesLabel')}</div>
          <textarea
            className="notes-textarea"
            value={page.notes}
            onChange={(e) => updatePage({ notes: e.target.value })}
            placeholder={t('notesPlaceholder')}
          />
        </div>
      </div>
    </div>
  );
};
