export interface Champion {
  id: number;
  key: string;
  name: string;
  title: string;
  tags: string[];
  iconUrl: string;
  splashUrl: string;
}

export interface Rune {
  id: number;
  key: string;
  name: string;
  altName?: string;
  iconUrl: string;
  shortDesc: string;
  longDesc: string;
}

export interface RuneSlot {
  runes: Rune[];
}

export interface RuneTree {
  id: number;
  key: string;
  name: string;
  iconUrl: string;
  accentColor: string;
  slots: RuneSlot[];
}

export interface StatShard {
  id: number;
  name: string;
  shortDesc: string;
  iconUrl: string;
}

export interface StatShardRow {
  rowName: string;
  shards: StatShard[];
}

export interface SummonerSpell {
  id: number;
  key: string;
  name: string;
  description: string;
  cooldown: number;
  iconUrl: string;
  isSr: boolean;
  isAram: boolean;
  modes: string[];
}

export interface Item {
  id: number;
  name: string;
  altNames?: string[];
  plaintext: string;
  description: string;
  totalGold: number;
  baseGold: number;
  sellGold: number;
  iconUrl: string;
  tags: string[];
  from?: number[];
  into?: number[];
  depth: number;
  isSr: boolean;
  isAram: boolean;
  stats?: Record<string, number>;
}

export interface GameDataBundle {
  version: string;
  language: string;
  champions: Champion[];
  runeTrees: RuneTree[];
  statShardRows: StatShardRow[];
  summonerSpells: SummonerSpell[];
  items: Item[];
  cachedAt: number;
  offline: boolean;
}

export interface RunePage {
  id: string;
  name: string;
  championId: number; // 0 = General
  primaryStyleId: number;
  subStyleId: number;
  selectedPerkIds: number[]; // 9 ints: [keystone, p1, p2, p3, s1, s2, shard1, shard2, shard3]
  spell1Id: number;
  spell2Id: number;
  linkedItemSetId: string;
  tags: string[];
  notes: string;
  mode: 'SR' | 'ARAM' | 'ALL';
  isPrimary: boolean;
  createdAt: number;
  updatedAt: number;
}

export interface ItemEntry {
  id: number;
  count: number;
}

export interface ItemBlock {
  id: string;
  title: string;
  items: ItemEntry[];
}

export interface ItemSet {
  id: string;
  title: string;
  championId: number; // 0 = General
  map: 'SR' | 'ARAM' | 'any';
  blocks: ItemBlock[];
  tags: string[];
  notes: string;
  createdAt: number;
  updatedAt: number;
}

export const ZOOM_MIN = 70;
export const ZOOM_MAX = 150;
export const ZOOM_STEP = 10;
export const ZOOM_DEFAULT = 100;

export interface Settings {
  language: 'es_ES' | 'en_US';
  zoomPercent: number;
  flashKey: 'D' | 'F';
  autoImportOnLockIn: boolean;
  autoImportSpells: boolean;
  autoSyncLinkedItems: boolean;
  managedRunePageId: number;
  managedRunePagePrefix: string;
  minimizeToTrayOnClose: boolean;
  hideToTrayInGame: boolean;
  showOnChampSelect: boolean;
  dormantModeInGame: boolean;
  autoUpdate: boolean;
  overlayEnabled: boolean;
  overlayHotkey: 'Ctrl+X' | 'Alt+X' | 'Ctrl+Shift+X' | 'F9';
  favoriteChampionIds: number[];
}

export interface Library {
  schemaVersion: number;
  runePages: RunePage[];
  itemSets: ItemSet[];
  settings: Settings;
}

export interface SummonerInfo {
  summonerId: number;
  accountId: number;
  displayName: string;
  gameName: string;
  tagLine: string;
}

export interface ChampSelectState {
  active: boolean;
  championId: number;
  isLockedIn: boolean;
  isHovering: boolean;
  spell1Id: number;
  spell2Id: number;
  assignedPosition: string;
  mapId: number;
  simulated: boolean;
}

export interface LCUStatus {
  connected: boolean;
  phase: string;
  summoner?: SummonerInfo | null;
  champSelect: ChampSelectState;
  inGame: boolean;
}

export interface LCURunePage {
  id: number;
  name: string;
  primaryStyleId: number;
  subStyleId: number;
  selectedPerkIds: number[];
  current: boolean;
  isActive: boolean;
  isEditable: boolean;
  isDeletable: boolean;
  isValid: boolean;
}

export interface ImportResult {
  runesImported: boolean;
  spellsImported: boolean;
  itemsSynced: boolean;
  appliedPageName: string;
  warning: string;
}

export interface SkillCappedBuildVariant {
  id: string;
  label: string;
  href: string;
}

export interface SkillCappedItemBlock {
  title: string;
  items: ItemEntry[];
}

export interface SkillCappedRuneNote {
  title: string;
  tree: string;
  runeId: number;
  runeId2?: number;
  text: string;
}

export interface SkillCappedSkillInsight {
  level: number;
  spell: string;
  title: string;
  text: string;
}

export interface SkillCappedSkillGuide {
  name: string;
  priority: string[];
  order: string[];
  insights: SkillCappedSkillInsight[];
}

export interface SkillCappedItemNote {
  section: string;
  title: string;
  itemIds: number[];
  text: string;
}

export interface SkillCappedGuide {
  url: string;
  championKey: string;
  championSlug: string;
  role: string;
  availableRoles: string[];
  patch: string;
  tier: string;
  activeBuildId: string;
  activeBuildName: string;
  builds: SkillCappedBuildVariant[];
  primaryStyleId: number;
  subStyleId: number;
  selectedPerkIds: number[];
  spell1Key: string;
  spell2Key: string;
  itemBlocks: SkillCappedItemBlock[];
  runeNotes: SkillCappedRuneNote[];
  skillGuide?: SkillCappedSkillGuide | null;
  itemNotes: SkillCappedItemNote[];
  advancedNotes: SkillCappedItemNote[];
}

export type UpdateState =
  | 'idle'
  | 'checking'
  | 'up_to_date'
  | 'available'
  | 'downloading'
  | 'ready'
  | 'restarting'
  | 'error';

export interface UpdateStatus {
  state: UpdateState;
  currentVersion: string;
  latestVersion?: string;
  releaseUrl?: string;
  releaseNotes?: string;
  downloadUrl?: string;
  installerUrl?: string;
  checksumUrl?: string;
  progress: number;
  error?: string;
}
