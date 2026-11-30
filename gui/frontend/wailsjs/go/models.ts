export namespace main {
	
	export class ChapterDTO {
	    index: number;
	    number: number;
	    title: string;
	    language: string;
	    group: string;
	    volume: number;
	    locked: boolean;
	    part?: string;
	    wholeTitle?: string;
	    unnumbered?: boolean;
	    linked?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChapterDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.number = source["number"];
	        this.title = source["title"];
	        this.language = source["language"];
	        this.group = source["group"];
	        this.volume = source["volume"];
	        this.locked = source["locked"];
	        this.part = source["part"];
	        this.wholeTitle = source["wholeTitle"];
	        this.unnumbered = source["unnumbered"];
	        this.linked = source["linked"];
	    }
	}
	export class DeleteInfo {
	    title: string;
	    dir: string;
	    whole: boolean;
	    files: number;
	    bytes: number;
	    permanent: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DeleteInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.dir = source["dir"];
	        this.whole = source["whole"];
	        this.files = source["files"];
	        this.bytes = source["bytes"];
	        this.permanent = source["permanent"];
	    }
	}
	export class Message {
	    key: string;
	    args?: Record<string, any>;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.args = source["args"];
	        this.text = source["text"];
	    }
	}
	export class FailureDTO {
	    label: string;
	    reason: string;
	    reasonMsg?: Message;
	
	    static createFrom(source: any = {}) {
	        return new FailureDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.reason = source["reason"];
	        this.reasonMsg = this.convertValues(source["reasonMsg"], Message);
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
	export class FilterDTO {
	    values: string[];
	    all: boolean;
	    selected: string;
	
	    static createFrom(source: any = {}) {
	        return new FilterDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.values = source["values"];
	        this.all = source["all"];
	        this.selected = source["selected"];
	    }
	}
	export class HistoryDTO {
	    title: string;
	    url: string;
	    site: string;
	    adult: boolean;
	    when: number;
	    done: number;
	    todo: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.url = source["url"];
	        this.site = source["site"];
	        this.adult = source["adult"];
	        this.when = source["when"];
	        this.done = source["done"];
	        this.todo = source["todo"];
	    }
	}
	export class HistoryEntry {
	    title: string;
	    url: string;
	    // Go type: time
	    date: any;
	
	    static createFrom(source: any = {}) {
	        return new HistoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.url = source["url"];
	        this.date = this.convertValues(source["date"], null);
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
	export class JobDTO {
	    title: string;
	    titleMsg?: Message;
	    tags: string;
	    number: number;
	    total: number;
	    done: number;
	    state: string;
	    reason: string;
	    reasonMsg?: Message;
	    status: string;
	    statusMsg?: Message;
	    volume: boolean;
	
	    static createFrom(source: any = {}) {
	        return new JobDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.titleMsg = this.convertValues(source["titleMsg"], Message);
	        this.tags = source["tags"];
	        this.number = source["number"];
	        this.total = source["total"];
	        this.done = source["done"];
	        this.state = source["state"];
	        this.reason = source["reason"];
	        this.reasonMsg = this.convertValues(source["reasonMsg"], Message);
	        this.status = source["status"];
	        this.statusMsg = this.convertValues(source["statusMsg"], Message);
	        this.volume = source["volume"];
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
	export class LibraryRefDTO {
	    at: number;
	    key: string;

	    static createFrom(source: any = {}) {
	        return new LibraryRefDTO(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.key = source["key"];
	    }
	}
	export class LibraryResultDTO {
	    saved: number;
	    existing: number;
	    failed: number;
	    locked: number;
	    cancelled: boolean;
	    error: string;
	    errorMsg?: Message;
	
	    static createFrom(source: any = {}) {
	        return new LibraryResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saved = source["saved"];
	        this.existing = source["existing"];
	        this.failed = source["failed"];
	        this.locked = source["locked"];
	        this.cancelled = source["cancelled"];
	        this.error = source["error"];
	        this.errorMsg = this.convertValues(source["errorMsg"], Message);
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
	export class LibraryEntryDTO {
	    at: number;
	    key: string;
	    url: string;
	    title: string;
	    line: number;
	    options: Record<string, string>;
	    folder: string;
	    problem: string;
	    problemMsg?: Message;
	    state: string;
	    result?: LibraryResultDTO;
	
	    static createFrom(source: any = {}) {
	        return new LibraryEntryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.key = source["key"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.line = source["line"];
	        this.options = source["options"];
	        this.folder = source["folder"];
	        this.problem = source["problem"];
	        this.problemMsg = this.convertValues(source["problemMsg"], Message);
	        this.state = source["state"];
	        this.result = this.convertValues(source["result"], LibraryResultDTO);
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
	export class LibraryDTO {
	    path: string;
	    exists: boolean;
	    error: string;
	    errorMsg?: Message;
	    outputDir: string;
	    entries: LibraryEntryDTO[];
	    keys: string[];
	    running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LibraryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.exists = source["exists"];
	        this.error = source["error"];
	        this.errorMsg = this.convertValues(source["errorMsg"], Message);
	        this.outputDir = source["outputDir"];
	        this.entries = this.convertValues(source["entries"], LibraryEntryDTO);
	        this.keys = source["keys"];
	        this.running = source["running"];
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
	export class LibraryStatusDTO {
	    running: boolean;
	    queued: number;
	    gen: number;
	
	    static createFrom(source: any = {}) {
	        return new LibraryStatusDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.queued = source["queued"];
	        this.gen = source["gen"];
	    }
	}
	export class LogDTO {
	    level: string;
	    text: string;
	    msg?: Message;
	
	    static createFrom(source: any = {}) {
	        return new LogDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.text = source["text"];
	        this.msg = this.convertValues(source["msg"], Message);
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
	
	export class OptionsDTO {
	    outputDir: string;
	    format: string;
	    readingDirection: string;
	    packAs: string;
	    language: string;
	    scanlator: string;
	    convertImages: string;
	    jpegQuality: number;
	    compress: boolean;
	    skipPages: string;
	    skipExisting: boolean;
	    filenameTemplate: string;
	    browserVisible: boolean;
	    seriesFolder: boolean;
	    ageCheck: boolean;
	    age: number;
	
	    static createFrom(source: any = {}) {
	        return new OptionsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputDir = source["outputDir"];
	        this.format = source["format"];
	        this.readingDirection = source["readingDirection"];
	        this.packAs = source["packAs"];
	        this.language = source["language"];
	        this.scanlator = source["scanlator"];
	        this.convertImages = source["convertImages"];
	        this.jpegQuality = source["jpegQuality"];
	        this.compress = source["compress"];
	        this.skipPages = source["skipPages"];
	        this.skipExisting = source["skipExisting"];
	        this.filenameTemplate = source["filenameTemplate"];
	        this.browserVisible = source["browserVisible"];
	        this.seriesFolder = source["seriesFolder"];
	        this.ageCheck = source["ageCheck"];
	        this.age = source["age"];
	    }
	}
	export class PrefsDTO {
	    uiLanguage?: string;
	    checkUpdates: boolean;
	    simpleStart: boolean;
	    sideWidth?: number;
	    logHeight?: number;
	
	    static createFrom(source: any = {}) {
	        return new PrefsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uiLanguage = source["uiLanguage"];
	        this.checkUpdates = source["checkUpdates"];
	        this.simpleStart = source["simpleStart"];
	        this.sideWidth = source["sideWidth"];
	        this.logHeight = source["logHeight"];
	    }
	}
	export class RunDTO {
	    chapters: number;
	    bundle: boolean;
	    volumes: boolean;
	    rows: number;
	
	    static createFrom(source: any = {}) {
	        return new RunDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chapters = source["chapters"];
	        this.bundle = source["bundle"];
	        this.volumes = source["volumes"];
	        this.rows = source["rows"];
	    }
	}
	export class UpdateDTO {
	    latest: string;
	    url: string;
	    oneClick: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.latest = source["latest"];
	        this.url = source["url"];
	        this.oneClick = source["oneClick"];
	    }
	}
	export class VolumesDTO {
	    text: string;
	    site: string;
	    listed: number;
	
	    static createFrom(source: any = {}) {
	        return new VolumesDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.site = source["site"];
	        this.listed = source["listed"];
	    }
	}
	export class SummaryDTO {
	    dir: string;
	    cancelled: boolean;
	    saved: number;
	    volumes: number;
	    parts: boolean;
	    bundled: boolean;
	    bundle: string;
	    skipped: number;
	    existing: number;
	    failures: FailureDTO[];
	    error: string;
	    errorMsg?: Message;
	
	    static createFrom(source: any = {}) {
	        return new SummaryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.cancelled = source["cancelled"];
	        this.saved = source["saved"];
	        this.volumes = source["volumes"];
	        this.parts = source["parts"];
	        this.bundled = source["bundled"];
	        this.bundle = source["bundle"];
	        this.skipped = source["skipped"];
	        this.existing = source["existing"];
	        this.failures = this.convertValues(source["failures"], FailureDTO);
	        this.error = source["error"];
	        this.errorMsg = this.convertValues(source["errorMsg"], Message);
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
	export class GroupDTO {
	    id: number;
	    title: string;
	    running: boolean;
	    cancelling: boolean;
	    run: RunDTO;
	    jobs: JobDTO[];
	    summary?: SummaryDTO;
	    restored: boolean;
	    url: string;
	    adult: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GroupDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.running = source["running"];
	        this.cancelling = source["cancelling"];
	        this.run = this.convertValues(source["run"], RunDTO);
	        this.jobs = this.convertValues(source["jobs"], JobDTO);
	        this.summary = this.convertValues(source["summary"], SummaryDTO);
	        this.restored = source["restored"];
	        this.url = source["url"];
	        this.adult = source["adult"];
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
	export class PermanentDTO {
	    id: number;
	    group: number;
	    dir: string;
	    files: number;
	    bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new PermanentDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.group = source["group"];
	        this.dir = source["dir"];
	        this.files = source["files"];
	        this.bytes = source["bytes"];
	    }
	}
	export class SiteBarDTO {
	    site: string;
	    title: string;
	    tags: string;
	    done: number;
	    total: number;
	    until: number;
	    parallel: number;
	    vpn: string;
	
	    static createFrom(source: any = {}) {
	        return new SiteBarDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.site = source["site"];
	        this.title = source["title"];
	        this.tags = source["tags"];
	        this.done = source["done"];
	        this.total = source["total"];
	        this.until = source["until"];
	        this.parallel = source["parallel"];
	        this.vpn = source["vpn"];
	    }
	}
	export class State {
	    url: string;
	    loading: boolean;
	    loaded: boolean;
	    loadError: string;
	    loadErrorMsg?: Message;
	    title: string;
	    adult: boolean;
	    chapterCount: number;
	    hasDuplicates: boolean;
	    hasGroupDuplicates: boolean;
	    stale: boolean;
	    loadedLanguage: string;
	    loadedScanlator: string;
	    selectedCount: number;
	    addTo: number;
	    fresh: number;
	    unchanged: boolean;
	    running: boolean;
	    cancelling: boolean;
	    groups: GroupDTO[];
	    sites: SiteBarDTO[];
	    vpn: string;
	    summary?: SummaryDTO;
	    options: OptionsDTO;
	    prefs: PrefsDTO;
	    volumes: VolumesDTO;
	    languages?: FilterDTO;
	    scanlators?: FilterDTO;
	    version: string;
	    releaseURL: string;
	    update?: UpdateDTO;
	    browserVisibleAuto: boolean;
	    browserAlert: string;
	    browserAlertMsg?: Message;
	    filenameTemplateDefault: string;
	    filenameTemplateWarning: string;
	    destination: string;
	    permanent?: PermanentDTO;
	    library: LibraryStatusDTO;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.loading = source["loading"];
	        this.loaded = source["loaded"];
	        this.loadError = source["loadError"];
	        this.loadErrorMsg = this.convertValues(source["loadErrorMsg"], Message);
	        this.title = source["title"];
	        this.adult = source["adult"];
	        this.chapterCount = source["chapterCount"];
	        this.hasDuplicates = source["hasDuplicates"];
	        this.hasGroupDuplicates = source["hasGroupDuplicates"];
	        this.stale = source["stale"];
	        this.loadedLanguage = source["loadedLanguage"];
	        this.loadedScanlator = source["loadedScanlator"];
	        this.selectedCount = source["selectedCount"];
	        this.addTo = source["addTo"];
	        this.fresh = source["fresh"];
	        this.unchanged = source["unchanged"];
	        this.running = source["running"];
	        this.cancelling = source["cancelling"];
	        this.groups = this.convertValues(source["groups"], GroupDTO);
	        this.sites = this.convertValues(source["sites"], SiteBarDTO);
	        this.vpn = source["vpn"];
	        this.summary = this.convertValues(source["summary"], SummaryDTO);
	        this.options = this.convertValues(source["options"], OptionsDTO);
	        this.prefs = this.convertValues(source["prefs"], PrefsDTO);
	        this.volumes = this.convertValues(source["volumes"], VolumesDTO);
	        this.languages = this.convertValues(source["languages"], FilterDTO);
	        this.scanlators = this.convertValues(source["scanlators"], FilterDTO);
	        this.version = source["version"];
	        this.releaseURL = source["releaseURL"];
	        this.update = this.convertValues(source["update"], UpdateDTO);
	        this.browserVisibleAuto = source["browserVisibleAuto"];
	        this.browserAlert = source["browserAlert"];
	        this.browserAlertMsg = this.convertValues(source["browserAlertMsg"], Message);
	        this.filenameTemplateDefault = source["filenameTemplateDefault"];
	        this.filenameTemplateWarning = source["filenameTemplateWarning"];
	        this.destination = source["destination"];
	        this.permanent = this.convertValues(source["permanent"], PermanentDTO);
	        this.library = this.convertValues(source["library"], LibraryStatusDTO);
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

