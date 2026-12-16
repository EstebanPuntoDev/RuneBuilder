import React, { useMemo, useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  ClipboardCopy,
  ClipboardPaste,
  Copy,
  Plus,
  RefreshCw,
  Save,
  Search,
  Trash2,
  X,
} from 'lucide-react';
import type { Item, ItemBlock, ItemSet } from '../types/models';
import type { TranslationKey } from '../i18n/translations';
import { useTooltip } from './Tooltip';

interface ItemSetEditorProps {
  itemSet: ItemSet;
  dirty: boolean;
  items: Item[];
  lcuConnected: boolean;
  syncing: boolean;
  copiedBlock: ItemBlock | null;
  onChange: (updated: ItemSet) => void;
  onSave: (set: ItemSet) => Promise<void>;
  onDuplicate: (set: ItemSet) => void;
  onCopyItemSet: (set: ItemSet) => void;
  onCopyBlock: (block: ItemBlock) => void;
  onDelete: (id: string) => void;
  onSyncToLol: () => Promise<void>;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

type DragPayload =
  | { kind: 'block'; blockId: string; index: number }
  | { kind: 'catalog'; itemId: number };

type DropTarget =
  | { kind: 'tile'; blockId: string; index: number; position: 'before' | 'after' }
  | { kind: 'block'; blockId: string };

type CategoryKey = 'all' | 'ad' | 'ap' | 'tank' | 'as' | 'crit' | 'boots' | 'support' | 'consumable';

const TRANSFORMED_ITEM_TO_BASE: Record<number, number> = {
  3040: 3003, // Seraph's Embrace -> Archangel's Staff
  3042: 3004, // Muramana -> Manamune
  3121: 3119, // Fimbulwinter -> Winter's Approach
  2530: 2526, // Diadem of Songs -> Whispering Circlet
  3866: 3865, // Runic Compass -> World Atlas
  3867: 3865, // Bounty of Worlds -> World Atlas
};

function normalizeSearchText(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
}

function matchesCategory(item: Item, cat: CategoryKey): boolean {
  if (cat === 'all') return true;
  const tags = item.tags || [];
  switch (cat) {
    case 'ad':
      return tags.includes('Damage') || tags.includes('ArmorPenetration') || tags.includes('LifeSteal');
    case 'ap':
      return tags.includes('SpellDamage') || tags.includes('MagicPenetration') || tags.includes('Mana');
    case 'tank':
      return tags.includes('Health') || tags.includes('Armor') || tags.includes('SpellBlock');
    case 'as':
      return tags.includes('AttackSpeed') || tags.includes('OnHit');
    case 'crit':
      return tags.includes('CriticalStrike');
    case 'boots':
      return tags.includes('Boots');
    case 'support':
      return tags.includes('GoldPer') || tags.includes('ManaRegen') || tags.includes('Vision');
    case 'consumable':
      return tags.includes('Consumable') || tags.includes('Trinket');
    default:
      return true;
  }
}

export const ItemSetEditor: React.FC<ItemSetEditorProps> = ({
  itemSet,
  dirty,
  items,
  lcuConnected,
  syncing,
  copiedBlock,
  onChange,
  onSave,
  onDuplicate,
  onCopyItemSet,
  onCopyBlock,
  onDelete,
  onSyncToLol,
  t,
}) => {
  const tooltip = useTooltip();
  const [activeBlockId, setActiveBlockId] = useState<string>(itemSet.blocks[0]?.id ?? '');
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState<CategoryKey>('all');
  const [dragPayload, setDragPayload] = useState<DragPayload | null>(null);
  const [dropTarget, setDropTarget] = useState<DropTarget | null>(null);

  const itemMap = useMemo(() => {
    const m = new Map<number, Item>();
    for (const it of items) m.set(it.id, it);
    for (const [transformedId, baseId] of Object.entries(TRANSFORMED_ITEM_TO_BASE)) {
      const base = m.get(baseId);
      if (base && !m.has(Number(transformedId))) {
        m.set(Number(transformedId), base);
      }
    }
    return m;
  }, [items]);

  const effectiveActiveBlockId = itemSet.blocks.some((b) => b.id === activeBlockId)
    ? activeBlockId
    : itemSet.blocks[0]?.id ?? '';

  const updateSet = (patch: Partial<ItemSet>) => {
    onChange({ ...itemSet, ...patch });
  };

  const handleAddBlock = () => {
    const newBlock: ItemBlock = {
      id: `blk-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
      title: `${t('blockSituational')} ${itemSet.blocks.length + 1}`,
      items: [],
    };
    updateSet({ blocks: [...itemSet.blocks, newBlock] });
    setActiveBlockId(newBlock.id);
  };

  const handlePasteBlock = () => {
    if (!copiedBlock) return;
    const pastedBlock: ItemBlock = {
      id: `blk-${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
      title: copiedBlock.title,
      items: copiedBlock.items.map((entry) => ({ ...entry })),
    };
    updateSet({ blocks: [...itemSet.blocks, pastedBlock] });
    setActiveBlockId(pastedBlock.id);
  };

  const handleRenameBlock = (blockId: string, title: string) => {
    updateSet({
      blocks: itemSet.blocks.map((b) => (b.id === blockId ? { ...b, title } : b)),
    });
  };

  const handleMoveBlock = (index: number, dir: -1 | 1) => {
    const target = index + dir;
    if (target < 0 || target >= itemSet.blocks.length) return;
    const copy = [...itemSet.blocks];
    [copy[index], copy[target]] = [copy[target], copy[index]];
    updateSet({ blocks: copy });
  };

  const handleDeleteBlock = (blockId: string) => {
    const next = itemSet.blocks.filter((b) => b.id !== blockId);
    updateSet({ blocks: next });
  };

  const handleAddItemToActiveBlock = (itemId: number) => {
    if (!effectiveActiveBlockId) return;
    updateSet({
      blocks: itemSet.blocks.map((b) => {
        if (b.id !== effectiveActiveBlockId) return b;
        return {
          ...b,
          items: [...b.items, { id: itemId, count: 1 }],
        };
      }),
    });
  };

  const handleRemoveItemAtIndex = (blockId: string, idx: number) => {
    updateSet({
      blocks: itemSet.blocks.map((b) => {
        if (b.id !== blockId) return b;
        const copy = [...b.items];
        copy.splice(idx, 1);
        return { ...b, items: copy };
      }),
    });
  };

  const commitDrop = (targetBlockId: string, insertIndex: number) => {
    if (!dragPayload) return;

    if (dragPayload.kind === 'catalog') {
      const nextBlocks = itemSet.blocks.map((b) => {
        if (b.id !== targetBlockId) return b;
        const copy = [...b.items];
        const clamped = Math.max(0, Math.min(insertIndex, copy.length));
        copy.splice(clamped, 0, { id: dragPayload.itemId, count: 1 });
        return { ...b, items: copy };
      });
      updateSet({ blocks: nextBlocks });
      setActiveBlockId(targetBlockId);
      setDragPayload(null);
      setDropTarget(null);
      return;
    }

    const { blockId: fromBlockId, index: fromIndex } = dragPayload;
    if (fromBlockId === targetBlockId) {
      if (insertIndex === fromIndex || insertIndex === fromIndex + 1) {
        setDragPayload(null);
        setDropTarget(null);
        return;
      }
      const nextBlocks = itemSet.blocks.map((b) => {
        if (b.id !== targetBlockId) return b;
        const copy = [...b.items];
        const [moved] = copy.splice(fromIndex, 1);
        if (!moved) return b;
        const adjusted = fromIndex < insertIndex ? insertIndex - 1 : insertIndex;
        const clamped = Math.max(0, Math.min(adjusted, copy.length));
        copy.splice(clamped, 0, moved);
        return { ...b, items: copy };
      });
      updateSet({ blocks: nextBlocks });
    } else {
      const sourceBlock = itemSet.blocks.find((b) => b.id === fromBlockId);
      const moved = sourceBlock?.items[fromIndex];
      if (!moved) {
        setDragPayload(null);
        setDropTarget(null);
        return;
      }
      const nextBlocks = itemSet.blocks.map((b) => {
        if (b.id === fromBlockId) {
          const copy = [...b.items];
          copy.splice(fromIndex, 1);
          return { ...b, items: copy };
        }
        if (b.id === targetBlockId) {
          const copy = [...b.items];
          const clamped = Math.max(0, Math.min(insertIndex, copy.length));
          copy.splice(clamped, 0, moved);
          return { ...b, items: copy };
        }
        return b;
      });
      updateSet({ blocks: nextBlocks });
      setActiveBlockId(targetBlockId);
    }

    setDragPayload(null);
    setDropTarget(null);
  };

  const handleTileDragStart = (e: React.DragEvent, blockId: string, index: number) => {
    tooltip.hide();
    setDragPayload({ kind: 'block', blockId, index });
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', `${blockId}:${index}`);
  };

  const handleCatalogDragStart = (e: React.DragEvent, itemId: number) => {
    tooltip.hide();
    setDragPayload({ kind: 'catalog', itemId });
    e.dataTransfer.effectAllowed = 'copy';
    e.dataTransfer.setData('text/plain', `catalog:${itemId}`);
  };

  const handleTileDragOver = (e: React.DragEvent, blockId: string, index: number) => {
    if (!dragPayload) return;
    e.preventDefault();
    e.stopPropagation();
    e.dataTransfer.dropEffect = dragPayload.kind === 'catalog' ? 'copy' : 'move';
    const rect = e.currentTarget.getBoundingClientRect();
    const position: 'before' | 'after' = e.clientX < rect.left + rect.width / 2 ? 'before' : 'after';
    setDropTarget((prev) =>
      prev?.kind === 'tile' &&
      prev.blockId === blockId &&
      prev.index === index &&
      prev.position === position
        ? prev
        : { kind: 'tile', blockId, index, position },
    );
  };

  const handleBlockDragOver = (e: React.DragEvent, blockId: string) => {
    if (!dragPayload) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = dragPayload.kind === 'catalog' ? 'copy' : 'move';
    setDropTarget((prev) =>
      prev?.kind === 'block' && prev.blockId === blockId ? prev : { kind: 'block', blockId },
    );
  };

  const handleTileDrop = (e: React.DragEvent, blockId: string, index: number) => {
    e.preventDefault();
    e.stopPropagation();
    const rect = e.currentTarget.getBoundingClientRect();
    const position: 'before' | 'after' = e.clientX < rect.left + rect.width / 2 ? 'before' : 'after';
    commitDrop(blockId, position === 'before' ? index : index + 1);
  };

  const handleBlockDrop = (e: React.DragEvent, blockId: string) => {
    e.preventDefault();
    e.stopPropagation();
    const targetBlock = itemSet.blocks.find((b) => b.id === blockId);
    commitDrop(blockId, targetBlock ? targetBlock.items.length : 0);
  };

  const handleDragEnd = () => {
    setDragPayload(null);
    setDropTarget(null);
  };

  const catalogItems = useMemo(() => {
    const q = normalizeSearchText(search.trim());
    const filtered = items.filter((it) => {
      if (itemSet.map === 'SR' && !it.isSr) return false;
      if (itemSet.map === 'ARAM' && !it.isAram) return false;
      if (!matchesCategory(it, category)) return false;
      if (!q) return true;
      return (
        normalizeSearchText(it.name).includes(q) ||
        (it.altNames ?? []).some((alt) => normalizeSearchText(alt).includes(q)) ||
        normalizeSearchText(it.plaintext).includes(q) ||
        normalizeSearchText(it.description).includes(q)
      );
    });
    if (!q) return filtered;

    const scoreName = (rawName: string): number => {
      const name = normalizeSearchText(rawName);
      if (name === q) return 0;
      if (name.startsWith(q)) return 1;
      if (name.includes(` ${q}`)) return 2;
      if (name.includes(q)) return 3;
      return 4;
    };

    const scoreItem = (it: Item): number => {
      let best = scoreName(it.name);
      for (const alt of it.altNames ?? []) {
        const s = scoreName(alt);
        if (s < best) best = s;
      }
      return best;
    };

    return filtered
      .map((it, idx) => ({ it, idx, score: scoreItem(it) }))
      .sort((a, b) => a.score - b.score || a.idx - b.idx)
      .map((entry) => entry.it);
  }, [items, itemSet.map, category, search]);

  const handleSaveClick = async () => {
    await onSave(itemSet);
  };

  const handleSyncClick = async () => {
    if (dirty) {
      await onSave(itemSet);
    }
    await onSyncToLol();
  };

  const categories: { key: CategoryKey; label: string }[] = [
    { key: 'all', label: t('catAll') },
    { key: 'ad', label: t('catAD') },
    { key: 'ap', label: t('catAP') },
    { key: 'tank', label: t('catTank') },
    { key: 'as', label: t('catAS') },
    { key: 'crit', label: t('catCrit') },
    { key: 'boots', label: t('catBoots') },
    { key: 'support', label: t('catSupport') },
    { key: 'consumable', label: t('catConsumable') },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 14, height: '100%' }}>
      {/* Meta Header */}
      <div className="forge-meta-bar" style={{ maxWidth: 1200, width: '100%', margin: '0 auto' }}>
        <input
          className="forge-title-input"
          value={itemSet.title}
          onChange={(e) => updateSet({ title: e.target.value })}
          placeholder={t('itemSetNamePlaceholder')}
        />

        <div className="forge-meta-controls">
          <div className="segmented">
            {(['SR', 'ARAM', 'any'] as const).map((m) => (
              <button
                key={m}
                className={itemSet.map === m ? 'active' : ''}
                onClick={() => updateSet({ map: m })}
              >
                {m === 'SR' ? t('modeSR') : m === 'ARAM' ? t('modeARAM') : t('modeALL')}
              </button>
            ))}
          </div>

          <button
            className={`btn btn-secondary ${dirty ? 'btn-save-dirty' : ''}`}
            onClick={handleSaveClick}
          >
            <Save size={13} />
            {dirty ? t('save') : t('saved')}
          </button>

          <button
            className="btn btn-secondary btn-icon"
            onClick={() => onCopyItemSet(itemSet)}
            title={t('copyItemSet')}
          >
            <ClipboardCopy size={13} />
          </button>

          <button
            className="btn btn-secondary btn-icon"
            onClick={() => onDuplicate(itemSet)}
            title={t('duplicate')}
          >
            <Copy size={13} />
          </button>

          <button
            className="btn btn-danger btn-icon"
            onClick={() => onDelete(itemSet.id)}
            title={t('delete')}
          >
            <Trash2 size={13} />
          </button>

          <button
            className="btn btn-brass"
            disabled={!lcuConnected || syncing}
            onClick={handleSyncClick}
            title={!lcuConnected ? t('waitingClient') : t('syncItemsToLol')}
          >
            <RefreshCw size={13} />
            {t('syncItemsToLol')}
          </button>
        </div>
      </div>

      {/* Main 2-Column Split: Blocks Builder + Riot Item Catalog */}
      <div className="items-layout" style={{ width: '100%', flex: 1, minHeight: 0 }}>
        {/* Left: Build Blocks */}
        <div className="items-builder-col">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span className="panel-eyebrow">
              {itemSet.blocks.length} bloques ·{' '}
              {itemSet.blocks.reduce((sum, b) => sum + b.items.length, 0)} {t('itemsCount')}
            </span>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
              {copiedBlock && (
                <button
                  className="btn btn-secondary"
                  style={{ height: 28, fontSize: 11.5, maxWidth: 190 }}
                  onClick={handlePasteBlock}
                  title={t('pasteBlockTooltip', {
                    name: copiedBlock.title || t('blockTitlePlaceholder'),
                    n: copiedBlock.items.length,
                  })}
                >
                  <ClipboardPaste size={12} style={{ flexShrink: 0 }} />
                  <span
                    style={{
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                    }}
                  >
                    {copiedBlock.title
                      ? t('pasteBlockNamed', { name: copiedBlock.title })
                      : t('pasteBlock')}
                  </span>
                </button>
              )}
              <button
                className="btn btn-secondary"
                style={{ height: 28, fontSize: 11.5 }}
                onClick={handleAddBlock}
              >
                <Plus size={12} />
                {t('addBlock')}
              </button>
            </div>
          </div>

          <div className="blocks-list">
            {itemSet.blocks.map((block, bIdx) => {
              const isTarget = block.id === effectiveActiveBlockId;
              const blockGold = block.items.reduce(
                (acc, entry) => acc + (itemMap.get(entry.id)?.totalGold ?? 0),
                0,
              );

              return (
                <div
                  key={block.id}
                  className={`item-block-card ${isTarget ? 'active-target' : ''}`}
                  onClick={() => setActiveBlockId(block.id)}
                >
                  <div className="block-header">
                    <input
                      className="block-title-input"
                      value={block.title}
                      onChange={(e) => handleRenameBlock(block.id, e.target.value)}
                      placeholder={t('blockTitlePlaceholder')}
                    />
                    {isTarget && (
                      <span
                        style={{
                          fontSize: 10,
                          fontWeight: 700,
                          color: 'var(--brass-light)',
                          background: 'rgba(200,170,110,0.14)',
                          padding: '2px 7px',
                          borderRadius: 99,
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {t('activeBlockBadge')}
                      </span>
                    )}
                    <span
                      style={{
                        fontFamily: 'var(--font-mono)',
                        fontSize: 11,
                        color: 'var(--brass)',
                        whiteSpace: 'nowrap',
                      }}
                    >
                      {blockGold} {t('goldUnit')}
                    </span>
                    <button
                      className="win-btn"
                      style={{ width: 24, height: 24 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        onCopyBlock(block);
                      }}
                      title={t('copyBlock')}
                      aria-label={t('copyBlock')}
                    >
                      <Copy size={12} />
                    </button>
                    <button
                      className="win-btn"
                      style={{ width: 24, height: 24 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        handleMoveBlock(bIdx, -1);
                      }}
                      disabled={bIdx === 0}
                    >
                      <ArrowUp size={12} />
                    </button>
                    <button
                      className="win-btn"
                      style={{ width: 24, height: 24 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        handleMoveBlock(bIdx, 1);
                      }}
                      disabled={bIdx === itemSet.blocks.length - 1}
                    >
                      <ArrowDown size={12} />
                    </button>
                    <button
                      className="win-btn close"
                      style={{ width: 24, height: 24 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        handleDeleteBlock(block.id);
                      }}
                      disabled={itemSet.blocks.length <= 1}
                    >
                      <X size={12} />
                    </button>
                  </div>

                  <div
                    className={`block-items-grid ${
                      dropTarget?.kind === 'block' && dropTarget.blockId === block.id
                        ? 'drag-over-block'
                        : ''
                    }`}
                    onDragOver={(e) => handleBlockDragOver(e, block.id)}
                    onDragLeave={(e) => {
                      if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                        setDropTarget((prev) => (prev?.blockId === block.id ? null : prev));
                      }
                    }}
                    onDrop={(e) => handleBlockDrop(e, block.id)}
                  >
                    {block.items.length === 0 ? (
                      <span style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
                        {t('blockEmptyHint')}
                      </span>
                    ) : (
                      block.items.map((entry, idx) => {
                        const it = itemMap.get(entry.id);
                        if (!it) return null;
                        const isDragging =
                          dragPayload?.kind === 'block' &&
                          dragPayload.blockId === block.id &&
                          dragPayload.index === idx;
                        const isDropBefore =
                          dropTarget?.kind === 'tile' &&
                          dropTarget.blockId === block.id &&
                          dropTarget.index === idx &&
                          dropTarget.position === 'before';
                        const isDropAfter =
                          dropTarget?.kind === 'tile' &&
                          dropTarget.blockId === block.id &&
                          dropTarget.index === idx &&
                          dropTarget.position === 'after';

                        return (
                          <div
                            key={`${entry.id}-${idx}`}
                            className={`block-item-tile ${isDragging ? 'is-dragging' : ''} ${
                              isDropBefore ? 'drop-before' : ''
                            } ${isDropAfter ? 'drop-after' : ''}`}
                            draggable
                            onDragStart={(e) => handleTileDragStart(e, block.id, idx)}
                            onDragOver={(e) => handleTileDragOver(e, block.id, idx)}
                            onDrop={(e) => handleTileDrop(e, block.id, idx)}
                            onDragEnd={handleDragEnd}
                            onContextMenu={(e) => {
                              e.preventDefault();
                              e.stopPropagation();
                              tooltip.hide();
                              handleRemoveItemAtIndex(block.id, idx);
                            }}
                            onMouseEnter={(e) => {
                              if (dragPayload) return;
                              tooltip.show(
                                {
                                  title: it.name,
                                  subtitle: `${it.totalGold} ${t('goldUnit')} · ${t('dragToReorder')} · ${t('removeItemHint')}`,
                                  html: it.description,
                                },
                                e,
                              );
                            }}
                            onMouseMove={(e) => {
                              if (!dragPayload) tooltip.move(e);
                            }}
                            onMouseLeave={tooltip.hide}
                          >
                            <img src={it.iconUrl} alt={it.name} draggable={false} />
                            {entry.count > 1 && (
                              <span className="item-count-badge">×{entry.count}</span>
                            )}
                            <button
                              type="button"
                              className="block-item-remove-btn"
                              draggable={false}
                              onMouseDown={(e) => e.stopPropagation()}
                              onClick={(e) => {
                                e.stopPropagation();
                                tooltip.hide();
                                handleRemoveItemAtIndex(block.id, idx);
                              }}
                              title={t('clickToRemove')}
                              aria-label={t('clickToRemove')}
                            >
                              <X size={11} />
                            </button>
                          </div>
                        );
                      })
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </div>

        {/* Right: Searchable Riot Item Catalog */}
        <div className="items-catalog-col">
          <div className="catalog-panel">
            <div className="search-box">
              <Search size={13} color="#616e82" />
              <input
                type="text"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && search.trim() && catalogItems.length > 0) {
                    e.preventDefault();
                    handleAddItemToActiveBlock(catalogItems[0].id);
                    if (!e.shiftKey) {
                      setSearch('');
                    }
                  } else if (e.key === 'Escape' && search) {
                    e.preventDefault();
                    setSearch('');
                  }
                }}
                placeholder={t('catalogSearch')}
              />
              {search.trim() && catalogItems.length > 0 && (
                <span className="kbd-hint" style={{ flexShrink: 0 }}>
                  ↵
                </span>
              )}
              {search && (
                <button onClick={() => setSearch('')} style={{ color: '#616e82' }}>
                  <X size={13} />
                </button>
              )}
            </div>

            <div className="catalog-cats">
              {categories.map((cat) => (
                <button
                  key={cat.key}
                  className={`cat-chip ${category === cat.key ? 'active' : ''}`}
                  onClick={() => setCategory(cat.key)}
                >
                  {cat.label}
                </button>
              ))}
            </div>

            <div className="catalog-grid">
              {catalogItems.map((it, idx) => (
                <button
                  key={it.id}
                  className={`catalog-item-btn ${search.trim() && idx === 0 ? 'first-match' : ''}`}
                  draggable
                  onDragStart={(e) => handleCatalogDragStart(e, it.id)}
                  onDragEnd={handleDragEnd}
                  onClick={() => handleAddItemToActiveBlock(it.id)}
                  onMouseEnter={(e) => {
                    if (dragPayload) return;
                    tooltip.show(
                      {
                        title: it.name,
                        subtitle: `${it.totalGold} ${t('goldUnit')}`,
                        html: it.description,
                      },
                      e,
                    );
                  }}
                  onMouseMove={(e) => {
                    if (!dragPayload) tooltip.move(e);
                  }}
                  onMouseLeave={tooltip.hide}
                >
                  <img src={it.iconUrl} alt={it.name} loading="lazy" draggable={false} />
                  <span className="catalog-item-gold">{it.totalGold}</span>
                </button>
              ))}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
