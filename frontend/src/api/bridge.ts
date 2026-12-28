import type {
  GameDataBundle,
  ImportResult,
  ItemSet,
  LCURunePage,
  LCUStatus,
  Library,
  RunePage,
  Settings,
  SkillCappedGuide,
  UpdateStatus,
} from '../types/models';

interface WailsAppAPI {
  GetGameData(lang: string, forceRefresh: boolean): Promise<GameDataBundle>;
  FetchSkillCappedGuide(
    championKey: string,
    role: string,
    buildID: string,
  ): Promise<SkillCappedGuide>;
  FetchSkillCappedByURL(rawURL: string): Promise<SkillCappedGuide>;
  GetLibrary(): Promise<Library>;
  SaveSettings(settings: Settings): Promise<Settings>;
  ToggleFavoriteChampion(championID: number): Promise<number[]>;
  SaveRunePage(page: RunePage): Promise<RunePage>;
  DeleteRunePage(id: string): Promise<void>;
  ReorderRunePages(championID: number, orderedIDs: string[]): Promise<RunePage[]>;
  SaveItemSet(set: ItemSet): Promise<ItemSet>;
  DeleteItemSet(id: string): Promise<void>;
  ReorderItemSets(championID: number, orderedIDs: string[]): Promise<ItemSet[]>;
  ExportLibraryJSON(): Promise<string>;
  ImportLibraryJSON(rawJSON: string, replace: boolean): Promise<Library>;
  GetLCUStatus(): Promise<LCUStatus>;
  GetLCURunePages(): Promise<LCURunePage[]>;
  PullCurrentRunePageFromLCU(championID: number): Promise<RunePage>;
  ImportRunePageToLCU(pageID: string): Promise<ImportResult>;
  SyncItemSetsToLCU(): Promise<number>;
  SimulateChampSelect(championID: number, mapID: number, lockedIn: boolean): Promise<LCUStatus>;
  StopSimulation(): Promise<LCUStatus>;
  WindowMinimize(): Promise<void>;
  WindowToggleMaximize(): Promise<void>;
  WindowClose(): Promise<void>;
  HideToTray(): Promise<void>;
  QuitApp(): Promise<void>;
  ToggleNotesOverlay(): Promise<boolean>;
  CloseNotesOverlay(): Promise<void>;
  GetAppVersion(): Promise<string>;
  WasJustUpdated(): Promise<boolean>;
  GetUpdateStatus(): Promise<UpdateStatus>;
  CheckForUpdates(manual: boolean): Promise<UpdateStatus>;
  InstallPendingUpdate(): Promise<void>;
}

declare global {
  interface Window {
    go?: {
      main?: {
        App?: WailsAppAPI;
      };
    };
    runtime?: {
      EventsOn(eventName: string, callback: (...data: any[]) => void): () => void;
    };
  }
}

function getApp(): WailsAppAPI {
  const api = window.go?.main?.App;
  if (!api) {
    throw new Error('Wails runtime bridge is not available');
  }
  return api;
}

export const bridge = {
  getGameData: (lang: string, forceRefresh = false) => getApp().GetGameData(lang, forceRefresh),
  fetchSkillCappedGuide: (championKey: string, role = '', buildID = '') =>
    getApp().FetchSkillCappedGuide(championKey, role, buildID),
  fetchSkillCappedByURL: (rawURL: string) => getApp().FetchSkillCappedByURL(rawURL),
  getLibrary: () => getApp().GetLibrary(),
  saveSettings: (settings: Settings) => getApp().SaveSettings(settings),
  toggleFavoriteChampion: (championID: number) => getApp().ToggleFavoriteChampion(championID),
  saveRunePage: (page: RunePage) => getApp().SaveRunePage(page),
  deleteRunePage: (id: string) => getApp().DeleteRunePage(id),
  reorderRunePages: (championID: number, orderedIDs: string[]) =>
    getApp().ReorderRunePages(championID, orderedIDs),
  saveItemSet: (set: ItemSet) => getApp().SaveItemSet(set),
  deleteItemSet: (id: string) => getApp().DeleteItemSet(id),
  reorderItemSets: (championID: number, orderedIDs: string[]) =>
    getApp().ReorderItemSets(championID, orderedIDs),
  exportLibraryJSON: () => getApp().ExportLibraryJSON(),
  importLibraryJSON: (rawJSON: string, replace = false) => getApp().ImportLibraryJSON(rawJSON, replace),
  getLCUStatus: () => getApp().GetLCUStatus(),
  getLCURunePages: () => getApp().GetLCURunePages(),
  pullCurrentRunePageFromLCU: (championID: number) => getApp().PullCurrentRunePageFromLCU(championID),
  importRunePageToLCU: (pageID: string) => getApp().ImportRunePageToLCU(pageID),
  syncItemSetsToLCU: () => getApp().SyncItemSetsToLCU(),
  simulateChampSelect: (championID: number, mapID: number, lockedIn: boolean) =>
    getApp().SimulateChampSelect(championID, mapID, lockedIn),
  stopSimulation: () => getApp().StopSimulation(),
  windowMinimize: () => window.go?.main?.App?.WindowMinimize(),
  windowToggleMaximize: () => window.go?.main?.App?.WindowToggleMaximize(),
  windowClose: () => window.go?.main?.App?.WindowClose(),
  hideToTray: () => window.go?.main?.App?.HideToTray(),
  quitApp: () => window.go?.main?.App?.QuitApp(),
  toggleNotesOverlay: () => window.go?.main?.App?.ToggleNotesOverlay(),
  closeNotesOverlay: () => window.go?.main?.App?.CloseNotesOverlay(),
  getAppVersion: () => getApp().GetAppVersion(),
  wasJustUpdated: () => getApp().WasJustUpdated(),
  getUpdateStatus: () => getApp().GetUpdateStatus(),
  checkForUpdates: (manual = true) => getApp().CheckForUpdates(manual),
  installPendingUpdate: () => getApp().InstallPendingUpdate(),
  onEvent: (eventName: string, callback: (...data: any[]) => void): (() => void) => {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn(eventName, callback);
    }
    return () => {};
  },
};
