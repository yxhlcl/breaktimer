export namespace main {
	
	export class AppInfo {
	    version: string;
	    configPath: string;
	    autoStart: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.configPath = source["configPath"];
	        this.autoStart = source["autoStart"];
	    }
	}
	export class Config {
	    focusMinutes: number;
	    breakMinutes: number;
	    overlayEnabled: boolean;
	    notifyEnabled: boolean;
	    allowSkip: boolean;
	    tipsEnabled: boolean;
	    autoStart: boolean;
	    dndEnabled: boolean;
	    dndStart: string;
	    dndEnd: string;
	    tips: string[];
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.focusMinutes = source["focusMinutes"];
	        this.breakMinutes = source["breakMinutes"];
	        this.overlayEnabled = source["overlayEnabled"];
	        this.notifyEnabled = source["notifyEnabled"];
	        this.allowSkip = source["allowSkip"];
	        this.tipsEnabled = source["tipsEnabled"];
	        this.autoStart = source["autoStart"];
	        this.dndEnabled = source["dndEnabled"];
	        this.dndStart = source["dndStart"];
	        this.dndEnd = source["dndEnd"];
	        this.tips = source["tips"];
	    }
	}
	export class State {
	    phase: string;
	    paused: boolean;
	    dndActive: boolean;
	    dndText: string;
	    remaining: number;
	    total: number;
	    pomodoros: number;
	    workSeconds: number;
	    breakSeconds: number;
	    focusMinutes: number;
	    breakMinutes: number;
	    tip: string;
	    overlayVisible: boolean;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phase = source["phase"];
	        this.paused = source["paused"];
	        this.dndActive = source["dndActive"];
	        this.dndText = source["dndText"];
	        this.remaining = source["remaining"];
	        this.total = source["total"];
	        this.pomodoros = source["pomodoros"];
	        this.workSeconds = source["workSeconds"];
	        this.breakSeconds = source["breakSeconds"];
	        this.focusMinutes = source["focusMinutes"];
	        this.breakMinutes = source["breakMinutes"];
	        this.tip = source["tip"];
	        this.overlayVisible = source["overlayVisible"];
	    }
	}

}

