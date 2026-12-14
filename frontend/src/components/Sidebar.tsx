import React, { useMemo, useState } from 'react';
import { Compass, Plus, Search, Sparkles, Star, Upload } from 'lucide-react';
import type { Champion, ItemSet, LCUStatus, RunePage } from '../types/models';
import type { TranslationKey } from '../i18n/translations';

interface SidebarProps {
  champions: Champion[];
  runePages: RunePage[];
  itemSets: ItemSet[];
  favorites: number[];
  selectedChampionId: number; // 0 = General
  lcuStatus: LCUStatus;
  onSelectChampion: (champId: number) => void;
  onToggleFavorite: (champId: number) => void;
  onQuickImportPage: (page: RunePage) => void;
  onCreatePageForChamp: (champId: number) => void;
  t: (k: TranslationKey, vars?: Record<string, string | number>) => string;
}

export const Sidebar: React.FC<SidebarProps> = ({
  champions,
  runePages,
  itemSets,
  favorites,
  selectedChampionId,
  lcuStatus,
  onSelectChampion,
  onToggleFavorite,
  onQuickImportPage,
  onCreatePageForChamp,
  t,
}) => {
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<'all' | 'saved' | 'favs'>('all');

  const favSet = useMemo(() => new Set(favorites), [favorites]);

  const counts = useMemo(() => {
    const runesMap = new Map<number, number>();
    const itemsMap = new Map<number, number>();
    for (const p of runePages) {
      runesMap.set(p.championId, (runesMap.get(p.championId) ?? 0) + 1);
    }
    for (const is of itemSets) {
      itemsMap.set(is.championId, (itemsMap.get(is.championId) ?? 0) + 1);
    }
    return { runesMap, itemsMap };
  }, [runePages, itemSets]);

  const champSelectChamp = useMemo(() => {
    if (!lcuStatus.champSelect.active || lcuStatus.champSelect.championId <= 0) return undefined;
    return champions.find((c) => c.id === lcuStatus.champSelect.championId);
  }, [lcuStatus.champSelect, champions]);

  const champSelectPages = useMemo(() => {
    if (!champSelectChamp) return [];
    return runePages.filter((p) => p.championId === champSelectChamp.id);
  }, [champSelectChamp, runePages]);

  const filteredChampions = useMemo(() => {
    const q = query.trim().toLowerCase();
    return champions
      .filter((c) => {
        if (filter === 'favs' && !favSet.has(c.id)) return false;
        if (filter === 'saved' && !counts.runesMap.has(c.id) && !counts.itemsMap.has(c.id)) {
          return false;
        }
        if (!q) return true;
        return c.name.toLowerCase().includes(q) || c.key.toLowerCase().includes(q);
      })
      .sort((a, b) => {
        const aFav = favSet.has(a.id) ? 1 : 0;
        const bFav = favSet.has(b.id) ? 1 : 0;
        if (aFav !== bFav) return bFav - aFav;
        return a.name.localeCompare(b.name);
      });
  }, [champions, query, filter, favSet, counts]);

  const genRunes = counts.runesMap.get(0) ?? 0;
  const genItems = counts.itemsMap.get(0) ?? 0;

  return (
    <aside className="sidebar">
      {champSelectChamp && (
        <div className="cs-live-card">
          <div className="cs-live-top">
            <span className="cs-live-label">
              <Sparkles size={11} style={{ verticalAlign: '-1px', marginRight: 4 }} />
              {t('champSelectBannerTitle')}
            </span>
            <span className="pill-mode-tag">
              {lcuStatus.champSelect.mapId === 12 ? t('modeARAM') : t('modeSR')}
            </span>
          </div>

          <div
            className="cs-live-champ"
            onClick={() => onSelectChampion(champSelectChamp.id)}
          >
            <img src={champSelectChamp.iconUrl} alt={champSelectChamp.name} />
            <div style={{ minWidth: 0 }}>
              <div style={{ fontWeight: 700, color: 'var(--parchment)', fontSize: 13 }}>
                {champSelectChamp.name}
              </div>
              <div style={{ fontSize: 11, color: 'var(--brass-light)' }}>
                {lcuStatus.champSelect.isLockedIn ? t('lockedIn') : t('hovering')}
              </div>
            </div>
          </div>

          {champSelectPages.length > 0 ? (
            <div className="cs-quick-pages">
              {champSelectPages.slice(0, 4).map((page) => (
                <button
                  key={page.id}
                  className="cs-quick-btn"
                  onClick={() => onQuickImportPage(page)}
                  title={t('importToLol')}
                >
                  <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {page.isPrimary ? '★ ' : ''}
                    {page.name}
                  </span>
                  <Upload size={12} color="#c8aa6e" style={{ flexShrink: 0, marginLeft: 6 }} />
                </button>
              ))}
            </div>
          ) : (
            <div style={{ marginTop: 8, fontSize: 11, color: 'var(--text-secondary)' }}>
              <div>{t('noPagesForChampYet')}</div>
              <button
                className="btn btn-brass"
                style={{ width: '100%', height: 27, marginTop: 6, fontSize: 11 }}
                onClick={() => onCreatePageForChamp(champSelectChamp.id)}
              >
                <Plus size={12} />
                {t('createNow')}
              </button>
            </div>
          )}
        </div>
      )}

      <div className="sidebar-search-wrap">
        <div className="search-box">
          <Search size={13} color="#616e82" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('searchChampions')}
          />
        </div>
      </div>

      <div className="sidebar-filters">
        <button
          className={`filter-tab ${filter === 'all' ? 'active' : ''}`}
          onClick={() => setFilter('all')}
        >
          {t('filterAll')}
        </button>
        <button
          className={`filter-tab ${filter === 'saved' ? 'active' : ''}`}
          onClick={() => setFilter('saved')}
        >
          {t('filterSaved')}
        </button>
        <button
          className={`filter-tab ${filter === 'favs' ? 'active' : ''}`}
          onClick={() => setFilter('favs')}
        >
          {t('filterFavs')}
        </button>
      </div>

      <div
        className={`sidebar-general-row ${selectedChampionId === 0 ? 'active' : ''}`}
        onClick={() => onSelectChampion(0)}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 9, minWidth: 0 }}>
          <Compass size={16} color="#c8aa6e" style={{ flexShrink: 0 }} />
          <div style={{ minWidth: 0 }}>
            <div style={{ fontSize: 12.5, fontWeight: 600, color: 'var(--parchment)' }}>
              {t('generalSection')}
            </div>
          </div>
        </div>
        <div className="champ-counts">
          {genRunes > 0 && <span className="mini-count">{genRunes}</span>}
          {genItems > 0 && <span className="mini-count items">{genItems}</span>}
        </div>
      </div>

      <div className="champ-list">
        {filteredChampions.map((champ) => {
          const rCount = counts.runesMap.get(champ.id) ?? 0;
          const iCount = counts.itemsMap.get(champ.id) ?? 0;
          const isFav = favSet.has(champ.id);
          const isSelected = selectedChampionId === champ.id;

          return (
            <div
              key={champ.id}
              className={`champ-row ${isSelected ? 'active' : ''}`}
              onClick={() => onSelectChampion(champ.id)}
            >
              <img
                className="champ-avatar"
                src={champ.iconUrl}
                alt={champ.name}
                loading="lazy"
              />
              <div className="champ-info">
                <div className="champ-name">{champ.name}</div>
              </div>
              <div className="champ-counts">
                {rCount > 0 && <span className="mini-count">{rCount}</span>}
                {iCount > 0 && <span className="mini-count items">{iCount}</span>}
                <button
                  className={`fav-star-btn ${isFav ? 'is-fav' : ''}`}
                  onClick={(e) => {
                    e.stopPropagation();
                    onToggleFavorite(champ.id);
                  }}
                  aria-label="Favorite"
                >
                  <Star size={13} fill={isFav ? 'currentColor' : 'none'} />
                </button>
              </div>
            </div>
          );
        })}
      </div>
    </aside>
  );
};
