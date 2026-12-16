export namespace gamedata {
	
	export class Champion {
	    id: number;
	    key: string;
	    name: string;
	    title: string;
	    tags: string[];
	    iconUrl: string;
	    splashUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new Champion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.title = source["title"];
	        this.tags = source["tags"];
	        this.iconUrl = source["iconUrl"];
	        this.splashUrl = source["splashUrl"];
	    }
	}
	export class Item {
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
	    from: number[];
	    into: number[];
	    depth: number;
	    isSr: boolean;
	    isAram: boolean;
	    stats: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.altNames = source["altNames"];
	        this.plaintext = source["plaintext"];
	        this.description = source["description"];
	        this.totalGold = source["totalGold"];
	        this.baseGold = source["baseGold"];
	        this.sellGold = source["sellGold"];
	        this.iconUrl = source["iconUrl"];
	        this.tags = source["tags"];
	        this.from = source["from"];
	        this.into = source["into"];
	        this.depth = source["depth"];
	        this.isSr = source["isSr"];
	        this.isAram = source["isAram"];
	        this.stats = source["stats"];
	    }
	}
	export class SummonerSpell {
	    id: number;
	    key: string;
	    name: string;
	    description: string;
	    cooldown: number;
	    iconUrl: string;
	    isSr: boolean;
	    isAram: boolean;
	    modes: string[];
	
	    static createFrom(source: any = {}) {
	        return new SummonerSpell(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.cooldown = source["cooldown"];
	        this.iconUrl = source["iconUrl"];
	        this.isSr = source["isSr"];
	        this.isAram = source["isAram"];
	        this.modes = source["modes"];
	    }
	}
	export class StatShard {
	    id: number;
	    name: string;
	    shortDesc: string;
	    iconUrl: string;
	
	    static createFrom(source: any = {}) {
	        return new StatShard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.shortDesc = source["shortDesc"];
	        this.iconUrl = source["iconUrl"];
	    }
	}
	export class StatShardRow {
	    rowName: string;
	    shards: StatShard[];
	
	    static createFrom(source: any = {}) {
	        return new StatShardRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rowName = source["rowName"];
	        this.shards = this.convertValues(source["shards"], StatShard);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Rune {
	    id: number;
	    key: string;
	    name: string;
	    altName?: string;
	    iconUrl: string;
	    shortDesc: string;
	    longDesc: string;
	
	    static createFrom(source: any = {}) {
	        return new Rune(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.altName = source["altName"];
	        this.iconUrl = source["iconUrl"];
	        this.shortDesc = source["shortDesc"];
	        this.longDesc = source["longDesc"];
	    }
	}
	export class RuneSlot {
	    runes: Rune[];
	
	    static createFrom(source: any = {}) {
	        return new RuneSlot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runes = this.convertValues(source["runes"], Rune);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuneTree {
	    id: number;
	    key: string;
	    name: string;
	    iconUrl: string;
	    accentColor: string;
	    slots: RuneSlot[];
	
	    static createFrom(source: any = {}) {
	        return new RuneTree(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.iconUrl = source["iconUrl"];
	        this.accentColor = source["accentColor"];
	        this.slots = this.convertValues(source["slots"], RuneSlot);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GameDataBundle {
	    version: string;
	    language: string;
	    champions: Champion[];
	    runeTrees: RuneTree[];
	    statShardRows: StatShardRow[];
	    summonerSpells: SummonerSpell[];
	    items: Item[];
	    cachedAt: number;
	    offline: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GameDataBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.language = source["language"];
	        this.champions = this.convertValues(source["champions"], Champion);
	        this.runeTrees = this.convertValues(source["runeTrees"], RuneTree);
	        this.statShardRows = this.convertValues(source["statShardRows"], StatShardRow);
	        this.summonerSpells = this.convertValues(source["summonerSpells"], SummonerSpell);
	        this.items = this.convertValues(source["items"], Item);
	        this.cachedAt = source["cachedAt"];
	        this.offline = source["offline"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	

}

export namespace lcu {
	
	export class ChampSelectState {
	    active: boolean;
	    championId: number;
	    isLockedIn: boolean;
	    isHovering: boolean;
	    spell1Id: number;
	    spell2Id: number;
	    assignedPosition: string;
	    mapId: number;
	    simulated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChampSelectState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.championId = source["championId"];
	        this.isLockedIn = source["isLockedIn"];
	        this.isHovering = source["isHovering"];
	        this.spell1Id = source["spell1Id"];
	        this.spell2Id = source["spell2Id"];
	        this.assignedPosition = source["assignedPosition"];
	        this.mapId = source["mapId"];
	        this.simulated = source["simulated"];
	    }
	}
	export class LCURunePage {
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
	
	    static createFrom(source: any = {}) {
	        return new LCURunePage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.primaryStyleId = source["primaryStyleId"];
	        this.subStyleId = source["subStyleId"];
	        this.selectedPerkIds = source["selectedPerkIds"];
	        this.current = source["current"];
	        this.isActive = source["isActive"];
	        this.isEditable = source["isEditable"];
	        this.isDeletable = source["isDeletable"];
	        this.isValid = source["isValid"];
	    }
	}
	export class SummonerInfo {
	    summonerId: number;
	    accountId: number;
	    displayName: string;
	    gameName: string;
	    tagLine: string;
	
	    static createFrom(source: any = {}) {
	        return new SummonerInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summonerId = source["summonerId"];
	        this.accountId = source["accountId"];
	        this.displayName = source["displayName"];
	        this.gameName = source["gameName"];
	        this.tagLine = source["tagLine"];
	    }
	}
	export class StatusSnapshot {
	    connected: boolean;
	    phase: string;
	    summoner?: SummonerInfo;
	    champSelect: ChampSelectState;
	    inGame: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StatusSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.phase = source["phase"];
	        this.summoner = this.convertValues(source["summoner"], SummonerInfo);
	        this.champSelect = this.convertValues(source["champSelect"], ChampSelectState);
	        this.inGame = source["inGame"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class ImportResult {
	    runesImported: boolean;
	    spellsImported: boolean;
	    itemsSynced: boolean;
	    appliedPageName: string;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runesImported = source["runesImported"];
	        this.spellsImported = source["spellsImported"];
	        this.itemsSynced = source["itemsSynced"];
	        this.appliedPageName = source["appliedPageName"];
	        this.warning = source["warning"];
	    }
	}

}

export namespace skillcapped {
	
	export class BuildVariant {
	    id: string;
	    label: string;
	    href: string;
	
	    static createFrom(source: any = {}) {
	        return new BuildVariant(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.href = source["href"];
	    }
	}
	export class ItemNote {
	    section: string;
	    title: string;
	    itemIds: number[];
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new ItemNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.section = source["section"];
	        this.title = source["title"];
	        this.itemIds = source["itemIds"];
	        this.text = source["text"];
	    }
	}
	export class SkillInsight {
	    level: number;
	    spell: string;
	    title: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new SkillInsight(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.spell = source["spell"];
	        this.title = source["title"];
	        this.text = source["text"];
	    }
	}
	export class SkillGuide {
	    name: string;
	    priority: string[];
	    order: string[];
	    insights: SkillInsight[];
	
	    static createFrom(source: any = {}) {
	        return new SkillGuide(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.priority = source["priority"];
	        this.order = source["order"];
	        this.insights = this.convertValues(source["insights"], SkillInsight);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuneNote {
	    title: string;
	    tree: string;
	    runeId: number;
	    runeId2?: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new RuneNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.tree = source["tree"];
	        this.runeId = source["runeId"];
	        this.runeId2 = source["runeId2"];
	        this.text = source["text"];
	    }
	}
	export class ItemEntry {
	    id: number;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new ItemEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.count = source["count"];
	    }
	}
	export class ItemBlock {
	    title: string;
	    items: ItemEntry[];
	
	    static createFrom(source: any = {}) {
	        return new ItemBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.items = this.convertValues(source["items"], ItemEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GuideResult {
	    url: string;
	    championKey: string;
	    championSlug: string;
	    role: string;
	    availableRoles: string[];
	    patch: string;
	    tier: string;
	    activeBuildId: string;
	    activeBuildName: string;
	    builds: BuildVariant[];
	    primaryStyleId: number;
	    subStyleId: number;
	    selectedPerkIds: number[];
	    spell1Key: string;
	    spell2Key: string;
	    itemBlocks: ItemBlock[];
	    runeNotes: RuneNote[];
	    skillGuide?: SkillGuide;
	    itemNotes: ItemNote[];
	    advancedNotes: ItemNote[];
	
	    static createFrom(source: any = {}) {
	        return new GuideResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.championKey = source["championKey"];
	        this.championSlug = source["championSlug"];
	        this.role = source["role"];
	        this.availableRoles = source["availableRoles"];
	        this.patch = source["patch"];
	        this.tier = source["tier"];
	        this.activeBuildId = source["activeBuildId"];
	        this.activeBuildName = source["activeBuildName"];
	        this.builds = this.convertValues(source["builds"], BuildVariant);
	        this.primaryStyleId = source["primaryStyleId"];
	        this.subStyleId = source["subStyleId"];
	        this.selectedPerkIds = source["selectedPerkIds"];
	        this.spell1Key = source["spell1Key"];
	        this.spell2Key = source["spell2Key"];
	        this.itemBlocks = this.convertValues(source["itemBlocks"], ItemBlock);
	        this.runeNotes = this.convertValues(source["runeNotes"], RuneNote);
	        this.skillGuide = this.convertValues(source["skillGuide"], SkillGuide);
	        this.itemNotes = this.convertValues(source["itemNotes"], ItemNote);
	        this.advancedNotes = this.convertValues(source["advancedNotes"], ItemNote);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	

}

export namespace storage {
	
	export class ItemEntry {
	    id: number;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new ItemEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.count = source["count"];
	    }
	}
	export class ItemBlock {
	    id: string;
	    title: string;
	    items: ItemEntry[];
	
	    static createFrom(source: any = {}) {
	        return new ItemBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.items = this.convertValues(source["items"], ItemEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ItemSet {
	    id: string;
	    title: string;
	    championId: number;
	    map: string;
	    blocks: ItemBlock[];
	    tags: string[];
	    notes: string;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ItemSet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.championId = source["championId"];
	        this.map = source["map"];
	        this.blocks = this.convertValues(source["blocks"], ItemBlock);
	        this.tags = source["tags"];
	        this.notes = source["notes"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Settings {
	    language: string;
	    zoomPercent: number;
	    flashKey: string;
	    autoImportOnLockIn: boolean;
	    autoImportSpells: boolean;
	    autoSyncLinkedItems: boolean;
	    managedRunePageId: number;
	    managedRunePagePrefix: string;
	    minimizeToTrayOnClose: boolean;
	    hideToTrayInGame: boolean;
	    dormantModeInGame: boolean;
	    favoriteChampionIds: number[];
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.language = source["language"];
	        this.zoomPercent = source["zoomPercent"];
	        this.flashKey = source["flashKey"];
	        this.autoImportOnLockIn = source["autoImportOnLockIn"];
	        this.autoImportSpells = source["autoImportSpells"];
	        this.autoSyncLinkedItems = source["autoSyncLinkedItems"];
	        this.managedRunePageId = source["managedRunePageId"];
	        this.managedRunePagePrefix = source["managedRunePagePrefix"];
	        this.minimizeToTrayOnClose = source["minimizeToTrayOnClose"];
	        this.hideToTrayInGame = source["hideToTrayInGame"];
	        this.dormantModeInGame = source["dormantModeInGame"];
	        this.favoriteChampionIds = source["favoriteChampionIds"];
	    }
	}
	export class RunePage {
	    id: string;
	    name: string;
	    championId: number;
	    primaryStyleId: number;
	    subStyleId: number;
	    selectedPerkIds: number[];
	    spell1Id: number;
	    spell2Id: number;
	    linkedItemSetId: string;
	    tags: string[];
	    notes: string;
	    mode: string;
	    isPrimary: boolean;
	    createdAt: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new RunePage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.championId = source["championId"];
	        this.primaryStyleId = source["primaryStyleId"];
	        this.subStyleId = source["subStyleId"];
	        this.selectedPerkIds = source["selectedPerkIds"];
	        this.spell1Id = source["spell1Id"];
	        this.spell2Id = source["spell2Id"];
	        this.linkedItemSetId = source["linkedItemSetId"];
	        this.tags = source["tags"];
	        this.notes = source["notes"];
	        this.mode = source["mode"];
	        this.isPrimary = source["isPrimary"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class Library {
	    schemaVersion: number;
	    runePages: RunePage[];
	    itemSets: ItemSet[];
	    settings: Settings;
	
	    static createFrom(source: any = {}) {
	        return new Library(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.runePages = this.convertValues(source["runePages"], RunePage);
	        this.itemSets = this.convertValues(source["itemSets"], ItemSet);
	        this.settings = this.convertValues(source["settings"], Settings);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

