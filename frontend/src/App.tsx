import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  BookOpen,
  CheckCircle2,
  ClipboardPaste,
  CloudDownload,
  Compass,
  Download,
  Moon,
  Package,
  Plus,
  RefreshCw,
  ShieldAlert,
  Sparkles,
  Star,
  X,
  ZoomIn,
} from 'lucide-react';
import { bridge } from './api/bridge';
import { getTranslator } from './i18n/translations';
import {
  ZOOM_DEFAULT,
  ZOOM_MAX,
  ZOOM_MIN,
  ZOOM_STEP,
  type GameDataBundle,
  type ItemBlock,
  type ItemSet,
  type LCUStatus,
  type Library,
  type RunePage,
  type Settings,
  type SkillCappedGuide,
  type UpdateStatus,
} from './types/models';
import { TitleBar } from './components/TitleBar';
import { Sidebar } from './components/Sidebar';
import { RuneForge } from './components/RuneForge';
import { ItemSetEditor } from './components/ItemSetEditor';
import { SettingsModal } from './components/SettingsModal';
import { CommandPalette } from './components/CommandPalette';
import {
  SkillCappedModal,
  resolveOrderedSpells,
  translateBlockTitle,
  type SkillCappedImportOptions,
} from './components/SkillCappedModal';
import { SkillCappedNotes, type NotesSectionFilter } from './components/SkillCappedNotes';

interface Toast {
  id: number;
  message: string;
  kind: 'info' | 'success' | 'error';
}

const DEFAULT_LCU_STATUS: LCUStatus = {
  connected: false,
  phase: 'None',
  summoner: null,
  inGame: false,
  champSelect: {
    active: false,
    championId: 0,
    isLockedIn: false,
    isHovering: false,
    spell1Id: 0,
    spell2Id: 0,
    assignedPosition: '',
    mapId: 11,
    simulated: false,
  },
};

const clampZoom = (val: number) =>
  Math.min(ZOOM_MAX, Math.max(ZOOM_MIN, Math.round(val || ZOOM_DEFAULT)));

function isItemSetModified(draft: ItemSet, saved: ItemSet): boolean {
  return (
    draft.title !== saved.title ||
    draft.map !== saved.map ||
    draft.notes !== saved.notes ||
    JSON.stringify(draft.tags) !== JSON.stringify(saved.tags) ||
    JSON.stringify(draft.blocks) !== JSON.stringify(saved.blocks)
  );
}

function isRunePageModified(draft: RunePage, saved: RunePage): boolean {
  return (
    draft.name !== saved.name ||
    draft.primaryStyleId !== saved.primaryStyleId ||
    draft.subStyleId !== saved.subStyleId ||
    draft.spell1Id !== saved.spell1Id ||
    draft.spell2Id !== saved.spell2Id ||
    draft.linkedItemSetId !== saved.linkedItemSetId ||
    draft.notes !== saved.notes ||
    draft.mode !== saved.mode ||
    draft.isPrimary !== saved.isPrimary ||
    JSON.stringify(draft.selectedPerkIds) !== JSON.stringify(saved.selectedPerkIds) ||
    JSON.stringify(draft.tags) !== JSON.stringify(saved.tags)
  );
}

function isSameSkillCappedItemSet(existing: ItemSet, candidate: ItemSet): boolean {
  if (existing.championId !== candidate.championId || existing.map !== candidate.map) {
    return false;
  }
  if (existing.blocks.length !== candidate.blocks.length) {
    return false;
  }
  for (let i = 0; i < existing.blocks.length; i++) {
    const a = existing.blocks[i];
    const b = candidate.blocks[i];
    if (a.title.trim().toLowerCase() !== b.title.trim().toLowerCase()) {
      return false;
    }
    if (a.items.length !== b.items.length) {
      return false;
    }
    for (let j = 0; j < a.items.length; j++) {
      const aCount = a.items[j].count || 1;
      const bCount = b.items[j].count || 1;
      if (a.items[j].id !== b.items[j].id || aCount !== bCount) {
        return false;
      }
    }
  }
  return true;
}

function isSameSkillCappedRunePage(existing: RunePage, candidate: RunePage): boolean {
  if (
    existing.championId !== candidate.championId ||
    existing.mode !== candidate.mode ||
    existing.primaryStyleId !== candidate.primaryStyleId ||
    existing.subStyleId !== candidate.subStyleId ||
    existing.spell1Id !== candidate.spell1Id ||
    existing.spell2Id !== candidate.spell2Id
  ) {
    return false;
  }
  for (let i = 0; i < 9; i++) {
    if ((existing.selectedPerkIds?.[i] ?? 0) !== (candidate.selectedPerkIds?.[i] ?? 0)) {
      return false;
    }
  }
  return true;
}

export function App() {
  const [gameData, setGameData] = useState<GameDataBundle | null>(null);
  const [library, setLibrary] = useState<Library | null>(null);
  const [lcuStatus, setLcuStatus] = useState<LCUStatus>(DEFAULT_LCU_STATUS);
  const [dormant, setDormant] = useState(false);
  const [zoomPercent, setZoomPercent] = useState<number>(ZOOM_DEFAULT);
  const [zoomHudVisible, setZoomHudVisible] = useState(false);

  const [selectedChampionId, setSelectedChampionId] = useState<number>(0);
  const [activeTab, setActiveTab] = useState<'runes' | 'items' | 'notes'>('runes');
  const [activeRunePageId, setActiveRunePageId] = useState<string>('');
  const [activeItemSetId, setActiveItemSetId] = useState<string>('');
  const [scGuideCache, setScGuideCache] = useState<Record<string, SkillCappedGuide>>({});

  const [runePageDrafts, setRunePageDrafts] = useState<Record<string, RunePage>>({});
  const [itemSetDrafts, setItemSetDrafts] = useState<Record<string, ItemSet>>({});
  const [copiedBlock, setCopiedBlock] = useState<ItemBlock | null>(null);
  const [copiedItemSet, setCopiedItemSet] = useState<ItemSet | null>(null);
  const [draggedRunePageId, setDraggedRunePageId] = useState<string | null>(null);
  const [runeDropTarget, setRuneDropTarget] = useState<{
    id: string;
    position: 'before' | 'after';
  } | null>(null);
  const [draggedItemSetId, setDraggedItemSetId] = useState<string | null>(null);
  const [itemSetDropTarget, setItemSetDropTarget] = useState<{
    id: string;
    position: 'before' | 'after';
  } | null>(null);

  const [settingsOpen, setSettingsOpen] = useState(false);
  const [cmdOpen, setCmdOpen] = useState(false);
  const [scOpen, setScOpen] = useState(false);
  const [overlayMode, setOverlayMode] = useState(false);
  const [overlayTab, setOverlayTab] = useState<'sc' | 'personal'>('sc');
  const [notesSectionFilter, setNotesSectionFilter] = useState<NotesSectionFilter>('all');
  const [importing, setImporting] = useState(false);
  const [syncingItems, setSyncingItems] = useState(false);
  const [loadError, setLoadError] = useState<string>('');
  const [toasts, setToasts] = useState<Toast[]>([]);
  const [updateStatus, setUpdateStatus] = useState<UpdateStatus>({
    state: 'idle',
    currentVersion: '1.0.0',
    progress: 0,
  });

  const lastAutoSwitchedChamp = useRef<number>(0);
  const lastRunePageByChampRef = useRef<Record<number, string>>({});
  const lastItemSetByChampRef = useRef<Record<number, string>>({});
  const saveActiveEditorRef = useRef<(() => Promise<void>) | null>(null);
  const zoomRef = useRef<number>(ZOOM_DEFAULT);
  const settingsRef = useRef<Settings | null>(null);
  const zoomHudTimerRef = useRef<number | null>(null);
  const zoomSaveTimerRef = useRef<number | null>(null);

  const language = library?.settings.language ?? 'es_ES';
  const t = useMemo(() => getTranslator(language), [language]);

  const pushToast = useCallback((message: string, kind: Toast['kind'] = 'info') => {
    const id = Date.now() + Math.random();
    setToasts((prev) => [...prev.slice(-3), { id, message, kind }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 3800);
  }, []);

  // Apply Dormant Mode class on body to freeze animations/transitions while in-game
  useEffect(() => {
    document.body.classList.toggle('dormant', dormant);
  }, [dormant]);

  // Apply UI zoom factor on document root CSS custom property
  useEffect(() => {
    const clamped = clampZoom(zoomPercent);
    zoomRef.current = clamped;
    document.documentElement.style.setProperty('--ui-zoom', String(clamped / 100));
  }, [zoomPercent]);

  useEffect(() => {
    settingsRef.current = library?.settings ?? null;
  }, [library]);

  useEffect(() => {
    return () => {
      if (zoomHudTimerRef.current !== null) window.clearTimeout(zoomHudTimerRef.current);
      if (zoomSaveTimerRef.current !== null) window.clearTimeout(zoomSaveTimerRef.current);
    };
  }, []);

  const applyZoom = useCallback((target: number, showHud: boolean) => {
    const next = clampZoom(target);
    zoomRef.current = next;
    setZoomPercent(next);
    setLibrary((prev) =>
      prev ? { ...prev, settings: { ...prev.settings, zoomPercent: next } } : prev,
    );

    if (showHud) {
      setZoomHudVisible(true);
      if (zoomHudTimerRef.current !== null) {
        window.clearTimeout(zoomHudTimerRef.current);
      }
      zoomHudTimerRef.current = window.setTimeout(() => {
        setZoomHudVisible(false);
      }, 1200);
    }

    if (zoomSaveTimerRef.current !== null) {
      window.clearTimeout(zoomSaveTimerRef.current);
    }
    zoomSaveTimerRef.current = window.setTimeout(() => {
      const currentSettings = settingsRef.current;
      if (!currentSettings) return;
      void bridge
        .saveSettings({ ...currentSettings, zoomPercent: next })
        .then((saved) => {
          setLibrary((prev) =>
            prev ? { ...prev, settings: { ...saved, zoomPercent: zoomRef.current } } : prev,
          );
        })
        .catch(() => {});
    }, 180);
  }, []);

  // Initial load: Library + GameData + LCU Status
  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const lib = await bridge.getLibrary();
        if (!active) return;
        setLibrary(lib);
        setZoomPercent(clampZoom(lib.settings.zoomPercent));

        const [bundle, status, updStatus, justUpdated] = await Promise.all([
          bridge.getGameData(lib.settings.language, false),
          bridge.getLCUStatus(),
          bridge.getUpdateStatus().catch(() => ({
            state: 'idle' as const,
            currentVersion: '1.0.0',
            progress: 0,
          })),
          bridge.wasJustUpdated().catch(() => false),
        ]);
        if (!active) return;
        setGameData(bundle);
        setLcuStatus(status);
        setUpdateStatus(updStatus);
        setDormant(status.inGame && lib.settings.dormantModeInGame);
        if (justUpdated) {
          const tInit = getTranslator(lib.settings.language);
          pushToast(
            tInit('toastUpdatedSuccess', { v: updStatus.currentVersion || '1.0.0' }),
            'success',
          );
        }

        // Select first champion that already has saved pages, or first favorite, or General
        if (lib.runePages.length > 0) {
          setSelectedChampionId(lib.runePages[0].championId);
          setActiveRunePageId(lib.runePages[0].id);
        } else if (lib.settings.favoriteChampionIds.length > 0) {
          setSelectedChampionId(lib.settings.favoriteChampionIds[0]);
        }
      } catch (err: any) {
        if (active) setLoadError(err?.message || String(err));
      }
    })();

    return () => {
      active = false;
    };
  }, []);

  // Subscribe to real-time push events from Go/LCU WebSocket
  useEffect(() => {
    const unsubStatus = bridge.onEvent('lcu:status', (snap: LCUStatus) => {
      setLcuStatus(snap);
      if (snap.champSelect?.active && snap.champSelect.championId > 0) {
        if (lastAutoSwitchedChamp.current !== snap.champSelect.championId) {
          lastAutoSwitchedChamp.current = snap.champSelect.championId;
          setSelectedChampionId(snap.champSelect.championId);
          setActiveTab('runes');
        }
      } else if (!snap.champSelect?.active) {
        lastAutoSwitchedChamp.current = 0;
      }
    });

    const unsubDormant = bridge.onEvent('app:dormant', (isDormant: boolean) => {
      setDormant(Boolean(isDormant));
    });

    const unsubAutoImport = bridge.onEvent('lcu:autoimport', (ev: any) => {
      if (ev?.success) {
        pushToast(`★ Auto-importado: ${ev.page}`, 'success');
      } else if (ev?.error) {
        pushToast(`Auto-import: ${ev.error}`, 'error');
      }
    });

    const unsubOverlay = bridge.onEvent('app:overlay', (open: boolean) => {
      setOverlayMode(Boolean(open));
      if (open) {
        setSettingsOpen(false);
        setCmdOpen(false);
        setScOpen(false);
      }
    });

    const unsubUpdater = bridge.onEvent('updater:status', (st: UpdateStatus) => {
      if (st) {
        setUpdateStatus(st);
      }
    });

    return () => {
      unsubStatus();
      unsubDormant();
      unsubAutoImport();
      unsubOverlay();
      unsubUpdater();
    };
  }, [pushToast]);

  // Global keyboard & wheel shortcuts (Ctrl+K quick search, Ctrl+ / Ctrl- / Ctrl+0 / Ctrl+Wheel zoom)
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (!(e.ctrlKey || e.metaKey) || e.altKey) return;

      if (e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setCmdOpen((o) => !o);
        return;
      }

      if (e.key.toLowerCase() === 's') {
        e.preventDefault();
        void saveActiveEditorRef.current?.();
        return;
      }

      if (e.key === '+' || e.key === '=' || e.code === 'NumpadAdd') {
        e.preventDefault();
        applyZoom(zoomRef.current + ZOOM_STEP, true);
        return;
      }

      if (e.key === '-' || e.key === '_' || e.code === 'NumpadSubtract') {
        e.preventDefault();
        applyZoom(zoomRef.current - ZOOM_STEP, true);
        return;
      }

      if (e.key === '0' || e.code === 'Numpad0') {
        e.preventDefault();
        applyZoom(ZOOM_DEFAULT, true);
      }
    };

    const onWheel = (e: WheelEvent) => {
      if (!(e.ctrlKey || e.metaKey) || e.altKey || e.deltaY === 0) return;
      e.preventDefault();
      applyZoom(zoomRef.current + (e.deltaY < 0 ? ZOOM_STEP : -ZOOM_STEP), true);
    };

    window.addEventListener('keydown', onKeyDown);
    window.addEventListener('wheel', onWheel, { passive: false });
    return () => {
      window.removeEventListener('keydown', onKeyDown);
      window.removeEventListener('wheel', onWheel);
    };
  }, [applyZoom]);

  // Close overlay quickly with Escape
  useEffect(() => {
    if (!overlayMode) return;
    const onEsc = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        void bridge.closeNotesOverlay();
      }
    };
    window.addEventListener('keydown', onEsc);
    return () => window.removeEventListener('keydown', onEsc);
  }, [overlayMode]);

  const selectedChampion = useMemo(
    () => gameData?.champions.find((c) => c.id === selectedChampionId),
    [gameData, selectedChampionId],
  );

  const csChampion = useMemo(
    () => gameData?.champions.find((c) => c.id === lcuStatus.champSelect.championId),
    [gameData, lcuStatus.champSelect.championId],
  );

  const champRunePages = useMemo(
    () => (library?.runePages ?? []).filter((p) => p.championId === selectedChampionId),
    [library, selectedChampionId],
  );

  const champItemSets = useMemo(
    () => (library?.itemSets ?? []).filter((is) => is.championId === selectedChampionId),
    [library, selectedChampionId],
  );

  // Item sets eligible to link from a rune page (this champion's + general item sets)
  const linkableItemSets = useMemo(
    () =>
      (library?.itemSets ?? []).filter(
        (is) => is.championId === selectedChampionId || is.championId === 0,
      ),
    [library, selectedChampionId],
  );

  // Resolve active rune page & item set while preserving unsaved session drafts
  const savedActiveRunePage = useMemo(() => {
    const preferredId =
      champRunePages.some((p) => p.id === activeRunePageId)
        ? activeRunePageId
        : lastRunePageByChampRef.current[selectedChampionId];
    return champRunePages.find((p) => p.id === preferredId) ?? champRunePages[0] ?? null;
  }, [champRunePages, activeRunePageId, selectedChampionId]);

  const draftPage = useMemo(
    () =>
      savedActiveRunePage
        ? (runePageDrafts[savedActiveRunePage.id] ?? savedActiveRunePage)
        : null,
    [savedActiveRunePage, runePageDrafts],
  );

  const isRunePageDirty = Boolean(savedActiveRunePage && runePageDrafts[savedActiveRunePage.id]);

  const savedActiveItemSet = useMemo(() => {
    const preferredId =
      champItemSets.some((s) => s.id === activeItemSetId)
        ? activeItemSetId
        : lastItemSetByChampRef.current[selectedChampionId];
    return champItemSets.find((s) => s.id === preferredId) ?? champItemSets[0] ?? null;
  }, [champItemSets, activeItemSetId, selectedChampionId]);

  const draftItemSet = useMemo(
    () =>
      savedActiveItemSet
        ? (itemSetDrafts[savedActiveItemSet.id] ?? savedActiveItemSet)
        : null,
    [savedActiveItemSet, itemSetDrafts],
  );

  const isItemSetDirty = Boolean(savedActiveItemSet && itemSetDrafts[savedActiveItemSet.id]);

  // Keep active IDs and per-champion memory synced
  useEffect(() => {
    const nextId = savedActiveRunePage?.id ?? '';
    if (nextId !== activeRunePageId) {
      setActiveRunePageId(nextId);
    }
    if (nextId) {
      lastRunePageByChampRef.current[selectedChampionId] = nextId;
    }
  }, [savedActiveRunePage, activeRunePageId, selectedChampionId]);

  useEffect(() => {
    const nextId = savedActiveItemSet?.id ?? '';
    if (nextId !== activeItemSetId) {
      setActiveItemSetId(nextId);
    }
    if (nextId) {
      lastItemSetByChampRef.current[selectedChampionId] = nextId;
    }
  }, [savedActiveItemSet, activeItemSetId, selectedChampionId]);

  const handleDraftRunePageChange = useCallback(
    (updated: RunePage) => {
      const saved = library?.runePages.find((p) => p.id === updated.id);
      setRunePageDrafts((prev) => {
        if (saved && !isRunePageModified(updated, saved)) {
          if (!(updated.id in prev)) return prev;
          const next = { ...prev };
          delete next[updated.id];
          return next;
        }
        return { ...prev, [updated.id]: updated };
      });
    },
    [library],
  );

  const handleDraftItemSetChange = useCallback(
    (updated: ItemSet) => {
      const saved = library?.itemSets.find((s) => s.id === updated.id);
      setItemSetDrafts((prev) => {
        if (saved && !isItemSetModified(updated, saved)) {
          if (!(updated.id in prev)) return prev;
          const next = { ...prev };
          delete next[updated.id];
          return next;
        }
        return { ...prev, [updated.id]: updated };
      });
    },
    [library],
  );

  const reloadLibrary = async () => {
    const lib = await bridge.getLibrary();
    setLibrary(lib);
    return lib;
  };

  // --- CRUD Handlers ---
  const createNewRunePage = async (champId: number) => {
    if (!gameData) return;
    const t0 = gameData.runeTrees[0];
    const t1 = gameData.runeTrees[1];
    const sRows = gameData.statShardRows;
    const champ = gameData.champions.find((c) => c.id === champId);
    const count = (library?.runePages ?? []).filter((p) => p.championId === champId).length;

    const newPage: RunePage = {
      id: '',
      name: champ ? `${champ.name} #${count + 1}` : `${t('generalSection')} #${count + 1}`,
      championId: champId,
      primaryStyleId: t0?.id ?? 8000,
      subStyleId: t1?.id ?? 8100,
      selectedPerkIds: [
        t0?.slots[0]?.runes[0]?.id ?? 8005,
        t0?.slots[1]?.runes[0]?.id ?? 9111,
        t0?.slots[2]?.runes[0]?.id ?? 9104,
        t0?.slots[3]?.runes[0]?.id ?? 8014,
        t1?.slots[1]?.runes[0]?.id ?? 8126,
        t1?.slots[2]?.runes[0]?.id ?? 8138,
        sRows[0]?.shards[0]?.id ?? 5008,
        sRows[1]?.shards[0]?.id ?? 5008,
        sRows[2]?.shards[0]?.id ?? 5011,
      ],
      spell1Id: 0,
      spell2Id: 0,
      linkedItemSetId: '',
      tags: [],
      notes: '',
      mode: lcuStatus.champSelect.active && lcuStatus.champSelect.mapId === 12 ? 'ARAM' : 'SR',
      isPrimary: champId > 0 && count === 0,
      createdAt: 0,
      updatedAt: 0,
    };

    const saved = await bridge.saveRunePage(newPage);
    await reloadLibrary();
    lastRunePageByChampRef.current[champId] = saved.id;
    setSelectedChampionId(champId);
    setActiveTab('runes');
    setActiveRunePageId(saved.id);
  };

  const handleSaveRunePage = async (page: RunePage) => {
    const saved = await bridge.saveRunePage(page);
    await reloadLibrary();
    setRunePageDrafts((prev) => {
      if (!(saved.id in prev)) return prev;
      const next = { ...prev };
      delete next[saved.id];
      return next;
    });
    lastRunePageByChampRef.current[saved.championId] = saved.id;
    setActiveRunePageId(saved.id);
  };

  const handleDuplicateRunePage = async (page: RunePage) => {
    const copy: RunePage = {
      ...page,
      id: '',
      name: `${page.name} (2)`,
      isPrimary: false,
      createdAt: 0,
      updatedAt: 0,
    };
    const saved = await bridge.saveRunePage(copy);
    await reloadLibrary();
    lastRunePageByChampRef.current[saved.championId] = saved.id;
    setActiveRunePageId(saved.id);
  };

  const handleDeleteRunePage = async (id: string) => {
    await bridge.deleteRunePage(id);
    setRunePageDrafts((prev) => {
      if (!(id in prev)) return prev;
      const next = { ...prev };
      delete next[id];
      return next;
    });
    if (lastRunePageByChampRef.current[selectedChampionId] === id) {
      delete lastRunePageByChampRef.current[selectedChampionId];
    }
    await reloadLibrary();
    setActiveRunePageId('');
  };

  const handleReorderRunePages = async (
    fromId: string,
    targetId: string,
    position: 'before' | 'after',
  ) => {
    const ids = champRunePages.map((p) => p.id);
    const fromIdx = ids.indexOf(fromId);
    const targetIdx = ids.indexOf(targetId);
    if (fromIdx === -1 || targetIdx === -1) return;

    const insertAt = position === 'before' ? targetIdx : targetIdx + 1;
    if (insertAt === fromIdx || insertAt === fromIdx + 1) return;

    const nextIds = [...ids];
    const [moved] = nextIds.splice(fromIdx, 1);
    const adjusted = fromIdx < insertAt ? insertAt - 1 : insertAt;
    nextIds.splice(adjusted, 0, moved);

    const champId = selectedChampionId;

    // Optimistic reorder in UI
    setLibrary((prev) => {
      if (!prev) return prev;
      const byId = new Map<string, RunePage>();
      const slots: number[] = [];
      prev.runePages.forEach((p, i) => {
        if (p.championId === champId) {
          byId.set(p.id, p);
          slots.push(i);
        }
      });
      const reordered = nextIds.map((id) => byId.get(id)).filter((p): p is RunePage => Boolean(p));
      if (reordered.length !== slots.length) return prev;
      const nextAll = [...prev.runePages];
      slots.forEach((slot, i) => {
        nextAll[slot] = reordered[i];
      });
      return { ...prev, runePages: nextAll };
    });

    try {
      const updatedPages = await bridge.reorderRunePages(champId, nextIds);
      setLibrary((prev) => (prev ? { ...prev, runePages: updatedPages } : prev));
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
      await reloadLibrary();
    }
  };

  const handleReorderItemSets = async (
    fromId: string,
    targetId: string,
    position: 'before' | 'after',
  ) => {
    const ids = champItemSets.map((s) => s.id);
    const fromIdx = ids.indexOf(fromId);
    const targetIdx = ids.indexOf(targetId);
    if (fromIdx === -1 || targetIdx === -1) return;

    const insertAt = position === 'before' ? targetIdx : targetIdx + 1;
    if (insertAt === fromIdx || insertAt === fromIdx + 1) return;

    const nextIds = [...ids];
    const [moved] = nextIds.splice(fromIdx, 1);
    const adjusted = fromIdx < insertAt ? insertAt - 1 : insertAt;
    nextIds.splice(adjusted, 0, moved);

    const champId = selectedChampionId;

    // Optimistic reorder in UI
    setLibrary((prev) => {
      if (!prev) return prev;
      const byId = new Map<string, ItemSet>();
      const slots: number[] = [];
      prev.itemSets.forEach((s, i) => {
        if (s.championId === champId) {
          byId.set(s.id, s);
          slots.push(i);
        }
      });
      const reordered = nextIds.map((id) => byId.get(id)).filter((s): s is ItemSet => Boolean(s));
      if (reordered.length !== slots.length) return prev;
      const nextAll = [...prev.itemSets];
      slots.forEach((slot, i) => {
        nextAll[slot] = reordered[i];
      });
      return { ...prev, itemSets: nextAll };
    });

    try {
      const updatedSets = await bridge.reorderItemSets(champId, nextIds);
      setLibrary((prev) => (prev ? { ...prev, itemSets: updatedSets } : prev));
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
      await reloadLibrary();
    }
  };

  const createNewItemSet = async (champId: number) => {
    const champ = gameData?.champions.find((c) => c.id === champId);
    const count = (library?.itemSets ?? []).filter((s) => s.championId === champId).length;
    const newSet: ItemSet = {
      id: '',
      title: champ ? `${champ.name} Build #${count + 1}` : `Build #${count + 1}`,
      championId: champId,
      map: lcuStatus.champSelect.active && lcuStatus.champSelect.mapId === 12 ? 'ARAM' : 'SR',
      blocks: [
        { id: `blk-start-${Date.now()}`, title: t('blockStarter'), items: [] },
        { id: `blk-core-${Date.now() + 1}`, title: t('blockCore'), items: [] },
        { id: `blk-sit-${Date.now() + 2}`, title: t('blockSituational'), items: [] },
      ],
      tags: [],
      notes: '',
      createdAt: 0,
      updatedAt: 0,
    };
    const saved = await bridge.saveItemSet(newSet);
    await reloadLibrary();
    lastItemSetByChampRef.current[champId] = saved.id;
    setSelectedChampionId(champId);
    setActiveTab('items');
    setActiveItemSetId(saved.id);
  };

  const handleSaveItemSet = async (set: ItemSet) => {
    const saved = await bridge.saveItemSet(set);
    await reloadLibrary();
    setItemSetDrafts((prev) => {
      if (!(saved.id in prev)) return prev;
      const next = { ...prev };
      delete next[saved.id];
      return next;
    });
    lastItemSetByChampRef.current[saved.championId] = saved.id;
    setActiveItemSetId(saved.id);
  };

  const handleDuplicateItemSet = async (set: ItemSet) => {
    const copy: ItemSet = {
      ...set,
      id: '',
      title: `${set.title} (2)`,
      createdAt: 0,
      updatedAt: 0,
    };
    const saved = await bridge.saveItemSet(copy);
    await reloadLibrary();
    lastItemSetByChampRef.current[saved.championId] = saved.id;
    setActiveItemSetId(saved.id);
  };

  const handleDeleteItemSet = async (id: string) => {
    await bridge.deleteItemSet(id);
    setItemSetDrafts((prev) => {
      if (!(id in prev)) return prev;
      const next = { ...prev };
      delete next[id];
      return next;
    });
    if (lastItemSetByChampRef.current[selectedChampionId] === id) {
      delete lastItemSetByChampRef.current[selectedChampionId];
    }
    await reloadLibrary();
    setActiveItemSetId('');
  };

  const handleCopyBlock = (block: ItemBlock) => {
    setCopiedBlock({
      id: block.id,
      title: block.title,
      items: block.items.map((entry) => ({ ...entry })),
    });
    pushToast(t('toastBlockCopied', { name: block.title || t('blockTitlePlaceholder') }), 'info');
  };

  const handleCopyItemSet = (set: ItemSet) => {
    setCopiedItemSet({
      ...set,
      blocks: set.blocks.map((b) => ({
        ...b,
        items: b.items.map((entry) => ({ ...entry })),
      })),
      tags: [...set.tags],
    });
    pushToast(t('toastItemSetCopied', { name: set.title || t('itemSetNamePlaceholder') }), 'info');
  };

  const handlePasteItemSet = async (champId: number) => {
    if (!copiedItemSet) return;
    const existingForChamp = (library?.itemSets ?? []).filter((s) => s.championId === champId);
    const hasSameTitle = existingForChamp.some((s) => s.title === copiedItemSet.title);
    const now = Date.now();
    const copy: ItemSet = {
      ...copiedItemSet,
      id: '',
      championId: champId,
      title: hasSameTitle ? `${copiedItemSet.title} (2)` : copiedItemSet.title,
      blocks: copiedItemSet.blocks.map((b, idx) => ({
        id: `blk-${now}-${idx}-${Math.random().toString(36).slice(2, 6)}`,
        title: b.title,
        items: b.items.map((entry) => ({ ...entry })),
      })),
      tags: [...copiedItemSet.tags],
      createdAt: 0,
      updatedAt: 0,
    };
    const saved = await bridge.saveItemSet(copy);
    await reloadLibrary();
    lastItemSetByChampRef.current[champId] = saved.id;
    setSelectedChampionId(champId);
    setActiveTab('items');
    setActiveItemSetId(saved.id);
    pushToast(t('toastItemSetPasted', { name: saved.title }), 'success');
  };

  saveActiveEditorRef.current = async () => {
    if (activeTab === 'items' && draftItemSet && isItemSetDirty) {
      await handleSaveItemSet(draftItemSet);
      pushToast(t('saved'), 'success');
    } else if (activeTab === 'runes' && draftPage && isRunePageDirty) {
      await handleSaveRunePage(draftPage);
      pushToast(t('saved'), 'success');
    }
  };

  const handleImportSkillCappedGuides = async (
    guides: SkillCappedGuide[],
    opts: SkillCappedImportOptions,
  ) => {
    if (!gameData || !library || guides.length === 0) return;

    const roleDisplay = (r: string) => {
      switch (r.toLowerCase()) {
        case 'top':
          return 'Top';
        case 'jungle':
          return 'Jungle';
        case 'mid':
          return 'Mid';
        case 'adc':
          return 'ADC';
        case 'support':
          return 'Support';
        default:
          return r ? r.toUpperCase() : 'SR';
      }
    };

    const knownItemSets = [...library.itemSets];
    const knownRunePages = [...library.runePages];

    let targetChampId = selectedChampionId;
    let firstSelectedPageId = '';
    let firstSelectedItemSetId = '';
    let lastLabel = '';
    let createdCount = 0;
    let skippedCount = 0;

    for (let idx = 0; idx < guides.length; idx++) {
      const g = guides[idx];
      const matchedChamp = gameData.champions.find(
        (c) =>
          c.key.toLowerCase() === g.championKey.toLowerCase() ||
          c.key.toLowerCase() === g.championSlug.toLowerCase(),
      );
      const champId = matchedChamp?.id ?? selectedChampionId;
      targetChampId = champId;

      const roleLbl = roleDisplay(g.role);
      const buildTitle = g.activeBuildName || 'Recommended Build';
      const displayName = `SC ${roleLbl} · ${buildTitle}`;
      lastLabel = displayName;

      let linkedItemSetId = '';
      if (opts.includeItems && g.itemBlocks.length > 0) {
        const now = Date.now() + idx * 10;
        const candidateSet: ItemSet = {
          id: '',
          title: displayName,
          championId: champId,
          map: 'SR',
          blocks: g.itemBlocks.map((b, bIdx) => ({
            id: `blk-sc-${now}-${bIdx}`,
            title: translateBlockTitle(b.title, opts.translateBlocks),
            items: b.items.map((entry) => ({ id: entry.id, count: entry.count || 1 })),
          })),
          tags: ['Skill-Capped', roleLbl],
          notes: g.patch ? `${g.url} (Patch ${g.patch})` : g.url,
          createdAt: 0,
          updatedAt: 0,
        };
        const existingSet = knownItemSets.find((s) => isSameSkillCappedItemSet(s, candidateSet));
        if (existingSet) {
          linkedItemSetId = existingSet.id;
          if (!firstSelectedItemSetId) firstSelectedItemSetId = existingSet.id;
          skippedCount++;
        } else {
          const savedSet = await bridge.saveItemSet(candidateSet);
          knownItemSets.push(savedSet);
          linkedItemSetId = savedSet.id;
          if (!firstSelectedItemSetId) firstSelectedItemSetId = savedSet.id;
          createdCount++;
        }
      }

      if (opts.includeRunes) {
        const [s1, s2] = resolveOrderedSpells(
          g.spell1Key,
          g.spell2Key,
          gameData.summonerSpells,
          library.settings.flashKey,
        );
        const perks = new Array<number>(9).fill(0);
        for (let i = 0; i < 9; i++) {
          perks[i] = g.selectedPerkIds[i] ?? 0;
        }
        const candidatePage: RunePage = {
          id: '',
          name: displayName,
          championId: champId,
          primaryStyleId: g.primaryStyleId || gameData.runeTrees[0]?.id || 8000,
          subStyleId: g.subStyleId || gameData.runeTrees[1]?.id || 8100,
          selectedPerkIds: perks,
          spell1Id: s1?.id ?? 0,
          spell2Id: s2?.id ?? 0,
          linkedItemSetId,
          tags: ['Skill-Capped', roleLbl],
          notes: g.patch ? `${g.url} (Patch ${g.patch})` : g.url,
          mode: 'SR',
          isPrimary: opts.markPrimary && idx === 0 && champId > 0,
          createdAt: 0,
          updatedAt: 0,
        };
        const existingPage = knownRunePages.find((p) =>
          isSameSkillCappedRunePage(p, candidatePage),
        );
        if (existingPage) {
          if (!firstSelectedPageId) firstSelectedPageId = existingPage.id;
          skippedCount++;
        } else {
          const savedPage = await bridge.saveRunePage(candidatePage);
          knownRunePages.push(savedPage);
          if (!firstSelectedPageId) firstSelectedPageId = savedPage.id;
          createdCount++;
        }
      }
    }

    if (createdCount > 0) {
      await reloadLibrary();
    }
    setSelectedChampionId(targetChampId);
    if (firstSelectedItemSetId) {
      lastItemSetByChampRef.current[targetChampId] = firstSelectedItemSetId;
      setActiveItemSetId(firstSelectedItemSetId);
    }
    if (firstSelectedPageId) {
      lastRunePageByChampRef.current[targetChampId] = firstSelectedPageId;
      setActiveRunePageId(firstSelectedPageId);
      setActiveTab('runes');
    } else if (firstSelectedItemSetId) {
      setActiveTab('items');
    }

    if (createdCount === 0 && skippedCount > 0) {
      pushToast(t('scAlreadyImportedToast'), 'info');
    } else if (skippedCount > 0) {
      pushToast(
        t('scImportedWithSkippedToast', { created: createdCount, skipped: skippedCount }),
        'success',
      );
    } else {
      pushToast(
        guides.length > 1
          ? t('scImportedAllToast', { n: guides.length })
          : t('scImportedToast', { name: lastLabel }),
        'success',
      );
    }
  };

  // --- LCU Actions ---
  const handleImportRunePageToLol = async (page: RunePage) => {
    setImporting(true);
    try {
      const res = await bridge.importRunePageToLCU(page.id);
      const parts = [`${t('toastRunesImported')} (${res.appliedPageName})`];
      if (res.spellsImported) parts.push(t('toastSpellsToo'));
      if (res.itemsSynced) parts.push(t('toastItemsToo'));
      pushToast(parts.join(' '), 'success');
      if (res.warning) pushToast(res.warning, 'info');
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    } finally {
      setImporting(false);
    }
  };

  const handlePullFromLol = async () => {
    try {
      const pulled = await bridge.pullCurrentRunePageFromLCU(selectedChampionId);
      await reloadLibrary();
      lastRunePageByChampRef.current[selectedChampionId] = pulled.id;
      setActiveTab('runes');
      setActiveRunePageId(pulled.id);
      pushToast(t('toastPulledFromLol'), 'success');
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    }
  };

  const handleSyncItemSets = async () => {
    setSyncingItems(true);
    try {
      const count = await bridge.syncItemSetsToLCU();
      pushToast(t('toastItemsSynced', { n: count }), 'success');
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    } finally {
      setSyncingItems(false);
    }
  };

  // --- Settings & Backup ---
  const handleUpdateSettings = async (next: Settings) => {
    const prevLang = library?.settings.language;
    const normalized: Settings = { ...next, zoomPercent: clampZoom(next.zoomPercent) };
    if (zoomSaveTimerRef.current !== null) {
      window.clearTimeout(zoomSaveTimerRef.current);
      zoomSaveTimerRef.current = null;
    }
    zoomRef.current = normalized.zoomPercent;
    setZoomPercent(normalized.zoomPercent);
    setLibrary((prev) => (prev ? { ...prev, settings: normalized } : prev));

    const saved = await bridge.saveSettings(normalized);
    setLibrary((prev) =>
      prev ? { ...prev, settings: { ...saved, zoomPercent: zoomRef.current } } : prev,
    );
    setDormant(lcuStatus.inGame && saved.dormantModeInGame);

    if (prevLang && prevLang !== saved.language) {
      try {
        const bundle = await bridge.getGameData(saved.language, false);
        setGameData(bundle);
      } catch (err: any) {
        pushToast(err?.message || String(err), 'error');
      }
    }
  };

  const handleToggleFavorite = async (champId: number) => {
    const nextFavs = await bridge.toggleFavoriteChampion(champId);
    setLibrary((prev) =>
      prev ? { ...prev, settings: { ...prev.settings, favoriteChampionIds: nextFavs } } : prev,
    );
  };

  const handleExportBackup = async () => {
    try {
      const json = await bridge.exportLibraryJSON();
      const blob = new Blob([json], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `runebuilder-backup-${new Date().toISOString().slice(0, 10)}.json`;
      a.click();
      URL.revokeObjectURL(url);
      pushToast(t('toastExported'), 'success');
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    }
  };

  const handleImportBackup = async (rawJson: string) => {
    try {
      const nextLib = await bridge.importLibraryJSON(rawJson, false);
      setLibrary(nextLib);
      pushToast(t('toastImportedLib'), 'success');
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    }
  };

  const handleCheckUpdates = async () => {
    try {
      const st = await bridge.checkForUpdates(true);
      setUpdateStatus(st);
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    }
  };

  const handleInstallUpdate = async () => {
    try {
      await bridge.installPendingUpdate();
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    }
  };

  const handleForceRefreshData = async () => {
    try {
      const bundle = await bridge.getGameData(language, true);
      setGameData(bundle);
      pushToast(t('toastRefreshedData', { v: bundle.version }), 'success');
    } catch (err: any) {
      pushToast(err?.message || String(err), 'error');
    }
  };

  const treeById = useMemo(() => {
    const m = new Map<number, { iconUrl: string; accentColor: string }>();
    for (const tr of gameData?.runeTrees ?? []) {
      m.set(tr.id, { iconUrl: tr.iconUrl, accentColor: tr.accentColor });
    }
    return m;
  }, [gameData]);

  const isFavSelected =
    selectedChampionId > 0 &&
    (library?.settings.favoriteChampionIds ?? []).includes(selectedChampionId);

  if (overlayMode && gameData && library) {
    const overlayHotkey = library.settings.overlayHotkey || 'Ctrl+X';
    const personalNotesPages = champRunePages.filter((p) => (p.notes ?? '').trim().length > 0);
    return (
      <div className="overlay-shell">
        <header className="overlay-header">
          <div className="overlay-champ">
            {selectedChampion ? (
              <img
                src={selectedChampion.iconUrl}
                alt={selectedChampion.name}
                className="overlay-champ-avatar"
              />
            ) : (
              <BookOpen size={16} color="#c8aa6e" />
            )}
            <span className="overlay-champ-name">
              {selectedChampion ? selectedChampion.name : t('scNotesTitle')}
            </span>
          </div>

          <div className="segmented no-drag">
            <button
              className={overlayTab === 'sc' ? 'active' : ''}
              onClick={() => setOverlayTab('sc')}
            >
              {t('tabScNotes')}
            </button>
            <button
              className={overlayTab === 'personal' ? 'active' : ''}
              onClick={() => setOverlayTab('personal')}
            >
              {t('overlayMyNotes')}
              {personalNotesPages.length > 0 ? ` (${personalNotesPages.length})` : ''}
            </button>
          </div>

          <div className="overlay-right no-drag">
            <span className="kbd-hint">{t('overlayCloseHint', { key: overlayHotkey })}</span>
            <button
              className="win-btn close"
              onClick={() => void bridge.closeNotesOverlay()}
              aria-label={t('close')}
            >
              <X size={15} />
            </button>
          </div>
        </header>

        <div className="overlay-body">
          {overlayTab === 'sc' ? (
            <SkillCappedNotes
              champion={selectedChampion}
              gameData={gameData}
              language={language}
              compact
              sectionFilter={notesSectionFilter}
              onChangeSectionFilter={setNotesSectionFilter}
              cachedGuide={
                selectedChampion ? scGuideCache[selectedChampion.key.toLowerCase()] : undefined
              }
              existingPagesCountForChamp={champRunePages.length}
              onCacheGuide={(key, g) =>
                setScGuideCache((prev) => ({ ...prev, [key]: g }))
              }
              onImportGuide={handleImportSkillCappedGuides}
              t={t}
            />
          ) : personalNotesPages.length === 0 ? (
            <div className="empty-forge" style={{ minHeight: 240 }}>
              <BookOpen size={24} color="#c8aa6e" />
              <p>{t('overlayNoCustomNotes')}</p>
            </div>
          ) : (
            <div className="sc-notes-cards-grid single-col">
              {personalNotesPages.map((p) => (
                <article key={p.id} className="sc-note-card">
                  <div className="sc-note-card-head">
                    <h4>
                      {p.isPrimary ? '★ ' : ''}
                      {p.name}
                    </h4>
                  </div>
                  <div className="sc-note-body" style={{ whiteSpace: 'pre-wrap' }}>
                    {p.notes}
                  </div>
                </article>
              ))}
            </div>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="app-shell">
      <TitleBar
        version={gameData?.version ?? ''}
        offline={Boolean(gameData?.offline)}
        lcuStatus={lcuStatus}
        activeChamp={csChampion}
        language={language}
        updateStatus={updateStatus}
        onInstallUpdate={handleInstallUpdate}
        onToggleLanguage={() => {
          if (!library) return;
          void handleUpdateSettings({
            ...library.settings,
            language: language === 'es_ES' ? 'en_US' : 'es_ES',
          });
        }}
        onOpenSearch={() => setCmdOpen(true)}
        onOpenSettings={() => setSettingsOpen(true)}
        t={t}
      />

      {dormant && (
        <div className="dormant-strip">
          <Moon size={13} />
          <span>{t('dormantBanner')}</span>
        </div>
      )}

      {!gameData || !library ? (
        <div className="loading-screen">
          {loadError ? (
            <>
              <ShieldAlert size={36} color="#e05252" />
              <div style={{ color: '#ffb4b4', fontWeight: 600 }}>{loadError}</div>
              <button className="btn btn-brass" onClick={() => window.location.reload()}>
                <RefreshCw size={14} /> Reintentar
              </button>
            </>
          ) : (
            <>
              <div className="loading-spinner" />
              <div style={{ fontFamily: 'var(--font-display)', fontSize: 16, color: 'var(--parchment)' }}>
                {t('loadingGameData')}
              </div>
              <div style={{ fontSize: 12, color: 'var(--text-secondary)' }}>
                {t('loadingSubtext')}
              </div>
            </>
          )}
        </div>
      ) : (
        <div className="app-body">
          <Sidebar
            champions={gameData.champions}
            runePages={library.runePages}
            itemSets={library.itemSets}
            favorites={library.settings.favoriteChampionIds}
            selectedChampionId={selectedChampionId}
            lcuStatus={lcuStatus}
            onSelectChampion={(id) => setSelectedChampionId(id)}
            onToggleFavorite={handleToggleFavorite}
            onQuickImportPage={handleImportRunePageToLol}
            onCreatePageForChamp={createNewRunePage}
            t={t}
          />

          <main className="stage">
            {selectedChampion && (
              <div
                className="stage-splash-bg"
                style={{ backgroundImage: `url(${selectedChampion.splashUrl})` }}
              />
            )}

            {/* Champion Header + 2 Linked Tabs */}
            <div className="stage-header">
              <div className="stage-header-top">
                <div className="stage-identity">
                  {selectedChampion ? (
                    <div className="stage-portrait-frame">
                      <img src={selectedChampion.iconUrl} alt={selectedChampion.name} />
                    </div>
                  ) : (
                    <div className="stage-general-emblem">
                      <Compass size={24} />
                    </div>
                  )}

                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                      <h1 className="stage-champ-title">
                        {selectedChampion ? selectedChampion.name : t('generalSection')}
                      </h1>
                      {selectedChampion && (
                        <button
                          className="win-btn"
                          style={{ color: isFavSelected ? 'var(--brass)' : 'var(--text-muted)' }}
                          onClick={() => handleToggleFavorite(selectedChampion.id)}
                        >
                          <Star size={15} fill={isFavSelected ? 'currentColor' : 'none'} />
                        </button>
                      )}
                    </div>
                    <div className="stage-champ-subtitle">
                      {selectedChampion ? selectedChampion.title : t('generalDesc')}
                    </div>
                  </div>
                </div>

                <div className="stage-actions">
                  <button
                    className="btn btn-secondary"
                    onClick={() => setScOpen(true)}
                    title={t('importSkillCappedTitle')}
                  >
                    <CloudDownload size={13} />
                    {t('importSkillCapped')}
                  </button>
                  {activeTab === 'items' ? (
                    <>
                      <button
                        className="btn btn-secondary"
                        disabled={!lcuStatus.connected || syncingItems}
                        onClick={handleSyncItemSets}
                      >
                        <RefreshCw size={13} />
                        {t('syncItemsToLol')}
                      </button>
                      {copiedItemSet && (
                        <button
                          className="btn btn-secondary"
                          onClick={() => handlePasteItemSet(selectedChampionId)}
                          title={t('pasteItemSetTooltip', { name: copiedItemSet.title })}
                        >
                          <ClipboardPaste size={13} />
                          {t('pasteItemSet')}
                        </button>
                      )}
                      <button
                        className="btn btn-brass"
                        onClick={() => createNewItemSet(selectedChampionId)}
                      >
                        <Plus size={14} />
                        {t('newItemSet')}
                      </button>
                    </>
                  ) : (
                    <>
                      <button
                        className="btn btn-secondary"
                        disabled={!lcuStatus.connected}
                        onClick={handlePullFromLol}
                        title={!lcuStatus.connected ? t('waitingClient') : t('pullFromLol')}
                      >
                        <Download size={13} />
                        {t('pullFromLol')}
                      </button>
                      <button
                        className="btn btn-brass"
                        onClick={() => createNewRunePage(selectedChampionId)}
                      >
                        <Plus size={14} />
                        {t('newRunePage')}
                      </button>
                    </>
                  )}
                </div>
              </div>

              <div className="stage-tabs">
                <button
                  className={`stage-tab ${activeTab === 'runes' ? 'active' : ''}`}
                  onClick={() => setActiveTab('runes')}
                >
                  <Sparkles size={14} />
                  {t('tabRunes')}
                  <span className="tab-count">{champRunePages.length}</span>
                </button>
                <button
                  className={`stage-tab ${activeTab === 'items' ? 'active' : ''}`}
                  onClick={() => setActiveTab('items')}
                >
                  <Package size={14} />
                  {t('tabItems')}
                  <span className="tab-count">{champItemSets.length}</span>
                </button>
                {selectedChampion && (
                  <button
                    className={`stage-tab ${activeTab === 'notes' ? 'active' : ''}`}
                    onClick={() => setActiveTab('notes')}
                  >
                    <BookOpen size={14} />
                    {t('tabScNotes')}
                  </button>
                )}
              </div>
            </div>

            {/* Sub-strip of saved pages / item sets for this champion */}
            {activeTab === 'runes' && champRunePages.length > 0 && (
              <div
                className="pages-strip"
                onDragOver={(e) => {
                  if (!draggedRunePageId) return;
                  e.preventDefault();
                  e.dataTransfer.dropEffect = 'move';
                }}
                onDrop={(e) => {
                  if (!draggedRunePageId) return;
                  e.preventDefault();
                  const lastPage = champRunePages[champRunePages.length - 1];
                  const fromId = draggedRunePageId;
                  setDraggedRunePageId(null);
                  setRuneDropTarget(null);
                  if (lastPage && lastPage.id !== fromId) {
                    void handleReorderRunePages(fromId, lastPage.id, 'after');
                  }
                }}
              >
                {champRunePages.map((p) => {
                  const effective = runePageDrafts[p.id] ?? p;
                  const hasUnsaved = Boolean(runePageDrafts[p.id]);
                  const pt = treeById.get(effective.primaryStyleId);
                  const st = treeById.get(effective.subStyleId);
                  const isDragging = draggedRunePageId === p.id;
                  const isDropBefore =
                    runeDropTarget?.id === p.id && runeDropTarget.position === 'before';
                  const isDropAfter =
                    runeDropTarget?.id === p.id && runeDropTarget.position === 'after';

                  return (
                    <button
                      key={p.id}
                      className={`page-pill draggable-pill ${
                        p.id === draftPage?.id ? 'active' : ''
                      } ${isDragging ? 'is-dragging' : ''} ${
                        isDropBefore ? 'drop-before' : ''
                      } ${isDropAfter ? 'drop-after' : ''}`}
                      draggable
                      title={t('dragToReorder')}
                      onDragStart={(e) => {
                        setDraggedRunePageId(p.id);
                        e.dataTransfer.effectAllowed = 'move';
                        e.dataTransfer.setData('text/plain', p.id);
                      }}
                      onDragOver={(e) => {
                        if (!draggedRunePageId || draggedRunePageId === p.id) return;
                        e.preventDefault();
                        e.stopPropagation();
                        e.dataTransfer.dropEffect = 'move';
                        const rect = e.currentTarget.getBoundingClientRect();
                        const position: 'before' | 'after' =
                          e.clientX < rect.left + rect.width / 2 ? 'before' : 'after';
                        setRuneDropTarget((prev) =>
                          prev?.id === p.id && prev.position === position
                            ? prev
                            : { id: p.id, position },
                        );
                      }}
                      onDragLeave={(e) => {
                        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                          setRuneDropTarget((prev) => (prev?.id === p.id ? null : prev));
                        }
                      }}
                      onDrop={(e) => {
                        if (!draggedRunePageId) return;
                        e.preventDefault();
                        e.stopPropagation();
                        const fromId = draggedRunePageId;
                        const rect = e.currentTarget.getBoundingClientRect();
                        const position: 'before' | 'after' =
                          e.clientX < rect.left + rect.width / 2 ? 'before' : 'after';
                        setDraggedRunePageId(null);
                        setRuneDropTarget(null);
                        if (fromId !== p.id) {
                          void handleReorderRunePages(fromId, p.id, position);
                        }
                      }}
                      onDragEnd={() => {
                        setDraggedRunePageId(null);
                        setRuneDropTarget(null);
                      }}
                      onClick={() => {
                        lastRunePageByChampRef.current[selectedChampionId] = p.id;
                        setActiveRunePageId(p.id);
                      }}
                    >
                      <span className="page-pill-trees">
                        {pt && <img src={pt.iconUrl} alt="" draggable={false} />}
                        {st && <img src={st.iconUrl} alt="" className="sub" draggable={false} />}
                      </span>
                      <span>
                        {effective.isPrimary ? '★ ' : ''}
                        {effective.name}
                      </span>
                      {effective.mode === 'ARAM' && <span className="pill-mode-tag">ARAM</span>}
                      {hasUnsaved && (
                        <span className="unsaved-dot" title={t('unsavedChangesTooltip')} />
                      )}
                    </button>
                  );
                })}
              </div>
            )}

            {activeTab === 'items' && champItemSets.length > 0 && (
              <div
                className="pages-strip"
                onDragOver={(e) => {
                  if (!draggedItemSetId) return;
                  e.preventDefault();
                  e.dataTransfer.dropEffect = 'move';
                }}
                onDrop={(e) => {
                  if (!draggedItemSetId) return;
                  e.preventDefault();
                  const lastSet = champItemSets[champItemSets.length - 1];
                  const fromId = draggedItemSetId;
                  setDraggedItemSetId(null);
                  setItemSetDropTarget(null);
                  if (lastSet && lastSet.id !== fromId) {
                    void handleReorderItemSets(fromId, lastSet.id, 'after');
                  }
                }}
              >
                {champItemSets.map((is) => {
                  const effective = itemSetDrafts[is.id] ?? is;
                  const hasUnsaved = Boolean(itemSetDrafts[is.id]);
                  const isDragging = draggedItemSetId === is.id;
                  const isDropBefore =
                    itemSetDropTarget?.id === is.id && itemSetDropTarget.position === 'before';
                  const isDropAfter =
                    itemSetDropTarget?.id === is.id && itemSetDropTarget.position === 'after';

                  return (
                    <button
                      key={is.id}
                      className={`page-pill draggable-pill ${
                        is.id === draftItemSet?.id ? 'active' : ''
                      } ${isDragging ? 'is-dragging' : ''} ${
                        isDropBefore ? 'drop-before' : ''
                      } ${isDropAfter ? 'drop-after' : ''}`}
                      draggable
                      title={t('dragToReorder')}
                      onDragStart={(e) => {
                        setDraggedItemSetId(is.id);
                        e.dataTransfer.effectAllowed = 'move';
                        e.dataTransfer.setData('text/plain', is.id);
                      }}
                      onDragOver={(e) => {
                        if (!draggedItemSetId || draggedItemSetId === is.id) return;
                        e.preventDefault();
                        e.stopPropagation();
                        e.dataTransfer.dropEffect = 'move';
                        const rect = e.currentTarget.getBoundingClientRect();
                        const position: 'before' | 'after' =
                          e.clientX < rect.left + rect.width / 2 ? 'before' : 'after';
                        setItemSetDropTarget((prev) =>
                          prev?.id === is.id && prev.position === position
                            ? prev
                            : { id: is.id, position },
                        );
                      }}
                      onDragLeave={(e) => {
                        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                          setItemSetDropTarget((prev) => (prev?.id === is.id ? null : prev));
                        }
                      }}
                      onDrop={(e) => {
                        if (!draggedItemSetId) return;
                        e.preventDefault();
                        e.stopPropagation();
                        const fromId = draggedItemSetId;
                        const rect = e.currentTarget.getBoundingClientRect();
                        const position: 'before' | 'after' =
                          e.clientX < rect.left + rect.width / 2 ? 'before' : 'after';
                        setDraggedItemSetId(null);
                        setItemSetDropTarget(null);
                        if (fromId !== is.id) {
                          void handleReorderItemSets(fromId, is.id, position);
                        }
                      }}
                      onDragEnd={() => {
                        setDraggedItemSetId(null);
                        setItemSetDropTarget(null);
                      }}
                      onClick={() => {
                        lastItemSetByChampRef.current[selectedChampionId] = is.id;
                        setActiveItemSetId(is.id);
                      }}
                    >
                      <Package size={13} color="#c8aa6e" />
                      <span>{effective.title}</span>
                      {effective.map === 'ARAM' && <span className="pill-mode-tag">ARAM</span>}
                      {hasUnsaved && (
                        <span className="unsaved-dot" title={t('unsavedChangesTooltip')} />
                      )}
                    </button>
                  );
                })}
              </div>
            )}

            {/* Main Editor Workspace */}
            <div className="stage-content">
              {activeTab === 'notes' ? (
                <SkillCappedNotes
                  champion={selectedChampion}
                  gameData={gameData}
                  language={language}
                  sectionFilter={notesSectionFilter}
                  onChangeSectionFilter={setNotesSectionFilter}
                  cachedGuide={
                    selectedChampion ? scGuideCache[selectedChampion.key.toLowerCase()] : undefined
                  }
                  existingPagesCountForChamp={champRunePages.length}
                  onCacheGuide={(key, g) =>
                    setScGuideCache((prev) => ({ ...prev, [key]: g }))
                  }
                  onImportGuide={handleImportSkillCappedGuides}
                  t={t}
                />
              ) : activeTab === 'runes' ? (
                draftPage ? (
                  <RuneForge
                    page={draftPage}
                    dirty={isRunePageDirty}
                    runeTrees={gameData.runeTrees}
                    statShardRows={gameData.statShardRows}
                    summonerSpells={gameData.summonerSpells}
                    availableItemSets={linkableItemSets}
                    flashKey={library.settings.flashKey}
                    lcuConnected={lcuStatus.connected}
                    importing={importing}
                    onChange={handleDraftRunePageChange}
                    onSave={handleSaveRunePage}
                    onDuplicate={handleDuplicateRunePage}
                    onDelete={handleDeleteRunePage}
                    onImportToLol={handleImportRunePageToLol}
                    t={t}
                  />
                ) : (
                  <div className="empty-forge">
                    <div className="empty-forge-crest">
                      <Sparkles size={26} />
                    </div>
                    <h3>{t('emptyRunesTitle')}</h3>
                    <p>{t('emptyRunesDesc')}</p>
                    <div style={{ display: 'flex', gap: 10, marginTop: 6 }}>
                      <button
                        className="btn btn-brass"
                        onClick={() => createNewRunePage(selectedChampionId)}
                      >
                        <Plus size={14} />
                        {t('newRunePage')}
                      </button>
                      {lcuStatus.connected && (
                        <button className="btn btn-secondary" onClick={handlePullFromLol}>
                          <Download size={14} />
                          {t('pullFromLol')}
                        </button>
                      )}
                    </div>
                  </div>
                )
              ) : draftItemSet ? (
                <ItemSetEditor
                  itemSet={draftItemSet}
                  dirty={isItemSetDirty}
                  items={gameData.items}
                  lcuConnected={lcuStatus.connected}
                  syncing={syncingItems}
                  copiedBlock={copiedBlock}
                  onChange={handleDraftItemSetChange}
                  onSave={handleSaveItemSet}
                  onDuplicate={handleDuplicateItemSet}
                  onCopyItemSet={handleCopyItemSet}
                  onCopyBlock={handleCopyBlock}
                  onDelete={handleDeleteItemSet}
                  onSyncToLol={handleSyncItemSets}
                  t={t}
                />
              ) : (
                <div className="empty-forge">
                  <div className="empty-forge-crest">
                    <Package size={26} />
                  </div>
                  <h3>{t('emptyItemsTitle')}</h3>
                  <p>{t('emptyItemsDesc')}</p>
                  <div style={{ display: 'flex', gap: 10, marginTop: 6 }}>
                    <button
                      className="btn btn-brass"
                      onClick={() => createNewItemSet(selectedChampionId)}
                    >
                      <Plus size={14} />
                      {t('newItemSet')}
                    </button>
                    {copiedItemSet && (
                      <button
                        className="btn btn-secondary"
                        onClick={() => handlePasteItemSet(selectedChampionId)}
                        title={t('pasteItemSetTooltip', { name: copiedItemSet.title })}
                      >
                        <ClipboardPaste size={14} />
                        {t('pasteItemSet')}
                      </button>
                    )}
                  </div>
                </div>
              )}
            </div>
          </main>
        </div>
      )}

      {scOpen && library && gameData && (
        <SkillCappedModal
          selectedChampion={selectedChampion}
          gameData={gameData}
          flashKey={library.settings.flashKey}
          language={language}
          existingPagesCountForChamp={champRunePages.length}
          onImportGuides={handleImportSkillCappedGuides}
          onClose={() => setScOpen(false)}
          t={t}
        />
      )}

      {settingsOpen && library && gameData && (
        <SettingsModal
          settings={library.settings}
          champions={gameData.champions}
          lcuConnected={lcuStatus.connected}
          updateStatus={updateStatus}
          onUpdateSettings={handleUpdateSettings}
          onCheckUpdates={handleCheckUpdates}
          onInstallUpdate={handleInstallUpdate}
          onForceRefreshData={handleForceRefreshData}
          onExportBackup={handleExportBackup}
          onImportBackup={handleImportBackup}
          onClose={() => setSettingsOpen(false)}
          t={t}
        />
      )}

      {cmdOpen && library && gameData && (
        <CommandPalette
          champions={gameData.champions}
          runePages={library.runePages}
          onSelectChampion={(id) => setSelectedChampionId(id)}
          onSelectPage={(page) => {
            lastRunePageByChampRef.current[page.championId] = page.id;
            setSelectedChampionId(page.championId);
            setActiveTab('runes');
            setActiveRunePageId(page.id);
          }}
          onClose={() => setCmdOpen(false)}
          t={t}
        />
      )}

      {zoomHudVisible && (
        <div className="zoom-hud" aria-live="polite">
          <ZoomIn size={13} color="#c8aa6e" />
          <span>{zoomPercent}%</span>
        </div>
      )}

      <div className="toast-stack">
        {toasts.map((toast) => (
          <div key={toast.id} className={`toast ${toast.kind}`}>
            {toast.kind === 'success' ? (
              <CheckCircle2 size={15} color="#3ec487" />
            ) : toast.kind === 'error' ? (
              <ShieldAlert size={15} color="#e05252" />
            ) : (
              <Sparkles size={15} color="#c8aa6e" />
            )}
            <span>{toast.message}</span>
          </div>
        ))}
      </div>
    </div>
  );
}

export default App;
