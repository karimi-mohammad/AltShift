export namespace config {
	
	export class Config {
	    hotkey: string;
	    mode: string;
	    method: string;
	    enabled: boolean;
	    startWithWindows: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hotkey = source["hotkey"];
	        this.mode = source["mode"];
	        this.method = source["method"];
	        this.enabled = source["enabled"];
	        this.startWithWindows = source["startWithWindows"];
	    }
	}

}

export namespace main {
	
	export class Settings {
	    hotkey: string;
	    hotkeyRegistered: string;
	    hotkeyOK: boolean;
	    hotkeyError: string;
	    mode: string;
	    method: string;
	    enabled: boolean;
	    startWithWindows: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hotkey = source["hotkey"];
	        this.hotkeyRegistered = source["hotkeyRegistered"];
	        this.hotkeyOK = source["hotkeyOK"];
	        this.hotkeyError = source["hotkeyError"];
	        this.mode = source["mode"];
	        this.method = source["method"];
	        this.enabled = source["enabled"];
	        this.startWithWindows = source["startWithWindows"];
	    }
	}

}

