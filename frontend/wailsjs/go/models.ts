export namespace git {
	
	export class Branch {
	    name: string;
	    target: string;
	    current: boolean;
	    upstream?: string;
	    remote?: string;
	    remoteBranch?: string;
	    ahead: number;
	    behind: number;
	    gone: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Branch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.target = source["target"];
	        this.current = source["current"];
	        this.upstream = source["upstream"];
	        this.remote = source["remote"];
	        this.remoteBranch = source["remoteBranch"];
	        this.ahead = source["ahead"];
	        this.behind = source["behind"];
	        this.gone = source["gone"];
	    }
	}
	export class Change {
	    path: string;
	    oldPath?: string;
	    status: string;
	    conflict?: string;
	
	    static createFrom(source: any = {}) {
	        return new Change(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.oldPath = source["oldPath"];
	        this.status = source["status"];
	        this.conflict = source["conflict"];
	    }
	}
	export class Commit {
	    hash: string;
	    parents: string[];
	    authorName: string;
	    authorEmail: string;
	    authorTime: number;
	    subject: string;
	
	    static createFrom(source: any = {}) {
	        return new Commit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.parents = source["parents"];
	        this.authorName = source["authorName"];
	        this.authorEmail = source["authorEmail"];
	        this.authorTime = source["authorTime"];
	        this.subject = source["subject"];
	    }
	}
	export class FileChange {
	    status: string;
	    path: string;
	    oldPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new FileChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.path = source["path"];
	        this.oldPath = source["oldPath"];
	    }
	}
	export class CommitDetail {
	    hash: string;
	    parents: string[];
	    authorName: string;
	    authorEmail: string;
	    authorTime: number;
	    subject: string;
	    committerName: string;
	    commitTime: number;
	    body: string;
	    files: FileChange[];
	
	    static createFrom(source: any = {}) {
	        return new CommitDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.parents = source["parents"];
	        this.authorName = source["authorName"];
	        this.authorEmail = source["authorEmail"];
	        this.authorTime = source["authorTime"];
	        this.subject = source["subject"];
	        this.committerName = source["committerName"];
	        this.commitTime = source["commitTime"];
	        this.body = source["body"];
	        this.files = this.convertValues(source["files"], FileChange);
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
	export class ConfigChange {
	    op: string;
	    scope?: string;
	    key?: string;
	    value?: string;
	    name?: string;
	    newName?: string;
	    url?: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigChange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.op = source["op"];
	        this.scope = source["scope"];
	        this.key = source["key"];
	        this.value = source["value"];
	        this.name = source["name"];
	        this.newName = source["newName"];
	        this.url = source["url"];
	    }
	}
	export class ConfigEntry {
	    scope: string;
	    origin: string;
	    key: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scope = source["scope"];
	        this.origin = source["origin"];
	        this.key = source["key"];
	        this.value = source["value"];
	    }
	}
	export class Segment {
	    conflict: boolean;
	    text?: string;
	    ours?: string;
	    base?: string;
	    theirs?: string;
	
	    static createFrom(source: any = {}) {
	        return new Segment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.conflict = source["conflict"];
	        this.text = source["text"];
	        this.ours = source["ours"];
	        this.base = source["base"];
	        this.theirs = source["theirs"];
	    }
	}
	export class Conflict {
	    path: string;
	    segments: Segment[];
	    hasOurs: boolean;
	    hasTheirs: boolean;
	    diff?: string;
	
	    static createFrom(source: any = {}) {
	        return new Conflict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.segments = this.convertValues(source["segments"], Segment);
	        this.hasOurs = source["hasOurs"];
	        this.hasTheirs = source["hasTheirs"];
	        this.diff = source["diff"];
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
	export class Event {
	    id: number;
	    command: string;
	    write: boolean;
	    start: number;
	    running: boolean;
	    durationMs: number;
	    exitCode: number;
	    output: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.command = source["command"];
	        this.write = source["write"];
	        this.start = source["start"];
	        this.running = source["running"];
	        this.durationMs = source["durationMs"];
	        this.exitCode = source["exitCode"];
	        this.output = source["output"];
	        this.error = source["error"];
	    }
	}
	
	export class FileCommit {
	    hash: string;
	    parents: string[];
	    authorName: string;
	    authorEmail: string;
	    authorTime: number;
	    subject: string;
	    body: string;
	    status: string;
	    path: string;
	    oldPath?: string;
	
	    static createFrom(source: any = {}) {
	        return new FileCommit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.parents = source["parents"];
	        this.authorName = source["authorName"];
	        this.authorEmail = source["authorEmail"];
	        this.authorTime = source["authorTime"];
	        this.subject = source["subject"];
	        this.body = source["body"];
	        this.status = source["status"];
	        this.path = source["path"];
	        this.oldPath = source["oldPath"];
	    }
	}
	export class Head {
	    hash: string;
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new Head(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.branch = source["branch"];
	    }
	}
	export class Operation {
	    kind: string;
	    ours: string;
	    theirs: string;
	    step: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new Operation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.ours = source["ours"];
	        this.theirs = source["theirs"];
	        this.step = source["step"];
	        this.total = source["total"];
	    }
	}
	export class Ref {
	    name: string;
	    kind: string;
	    target: string;
	
	    static createFrom(source: any = {}) {
	        return new Ref(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.target = source["target"];
	    }
	}
	
	export class Stash {
	    ref: string;
	    hash: string;
	    message: string;
	    time: number;
	
	    static createFrom(source: any = {}) {
	        return new Stash(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.hash = source["hash"];
	        this.message = source["message"];
	        this.time = source["time"];
	    }
	}
	export class Status {
	    staged: Change[];
	    unstaged: Change[];
	    conflicted: Change[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.staged = this.convertValues(source["staged"], Change);
	        this.unstaged = this.convertValues(source["unstaged"], Change);
	        this.conflicted = this.convertValues(source["conflicted"], Change);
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

export namespace graph {
	
	export class Segment {
	    from: number;
	    to: number;
	    color: number;
	
	    static createFrom(source: any = {}) {
	        return new Segment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.color = source["color"];
	    }
	}
	export class Row {
	    col: number;
	    color: number;
	    up: Segment[];
	    down: Segment[];
	    width: number;
	
	    static createFrom(source: any = {}) {
	        return new Row(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.col = source["col"];
	        this.color = source["color"];
	        this.up = this.convertValues(source["up"], Segment);
	        this.down = this.convertValues(source["down"], Segment);
	        this.width = source["width"];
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
	
	export class About {
	    version: string;
	    commit: string;
	    dirty: boolean;
	    date: string;
	    platform: string;
	    repo: string;
	
	    static createFrom(source: any = {}) {
	        return new About(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.commit = source["commit"];
	        this.dirty = source["dirty"];
	        this.date = source["date"];
	        this.platform = source["platform"];
	        this.repo = source["repo"];
	    }
	}
	export class CLIStatus {
	    supported: boolean;
	    installed: boolean;
	    link: string;
	
	    static createFrom(source: any = {}) {
	        return new CLIStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supported = source["supported"];
	        this.installed = source["installed"];
	        this.link = source["link"];
	    }
	}
	export class FileContent {
	    text: string;
	    binary: boolean;
	    truncated: boolean;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new FileContent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.binary = source["binary"];
	        this.truncated = source["truncated"];
	        this.size = source["size"];
	    }
	}
	export class History {
	    name: string;
	    root: string;
	    commits: git.Commit[];
	    rows: graph.Row[];
	    refs: git.Ref[];
	    head: git.Head;
	    branches: git.Branch[];
	    stashes: git.Stash[];
	    op: git.Operation;
	    remotes: string[];
	    lastFetch: number;
	
	    static createFrom(source: any = {}) {
	        return new History(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.root = source["root"];
	        this.commits = this.convertValues(source["commits"], git.Commit);
	        this.rows = this.convertValues(source["rows"], graph.Row);
	        this.refs = this.convertValues(source["refs"], git.Ref);
	        this.head = this.convertValues(source["head"], git.Head);
	        this.branches = this.convertValues(source["branches"], git.Branch);
	        this.stashes = this.convertValues(source["stashes"], git.Stash);
	        this.op = this.convertValues(source["op"], git.Operation);
	        this.remotes = source["remotes"];
	        this.lastFetch = source["lastFetch"];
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
	export class Recent {
	    path: string;
	    name: string;
	    opened: number;
	
	    static createFrom(source: any = {}) {
	        return new Recent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.opened = source["opened"];
	    }
	}
	export class Tab {
	    id: string;
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new Tab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class Tabs {
	    list: Tab[];
	    active: string;
	
	    static createFrom(source: any = {}) {
	        return new Tabs(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.list = this.convertValues(source["list"], Tab);
	        this.active = source["active"];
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
	export class UpdateInfo {
	    current: string;
	    latest: string;
	    available: boolean;
	    notes: string;
	    url: string;
	    asset: string;
	    target: string;
	    canInstall: boolean;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.available = source["available"];
	        this.notes = source["notes"];
	        this.url = source["url"];
	        this.asset = source["asset"];
	        this.target = source["target"];
	        this.canInstall = source["canInstall"];
	        this.reason = source["reason"];
	    }
	}

}

