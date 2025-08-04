export namespace systeminfo {
	
	export class SystemInfo {
	    os: string;
	    cpuUsage: number;
	    memoryUsage: number;
	    wslInstalled: boolean;
	    wslIp: string;
	    diskFreeGB: number;
	    dockerExist: boolean;
	    isBDUp: boolean;
	    isBackUp: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SystemInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.cpuUsage = source["cpuUsage"];
	        this.memoryUsage = source["memoryUsage"];
	        this.wslInstalled = source["wslInstalled"];
	        this.wslIp = source["wslIp"];
	        this.diskFreeGB = source["diskFreeGB"];
	        this.dockerExist = source["dockerExist"];
	        this.isBDUp = source["isBDUp"];
	        this.isBackUp = source["isBackUp"];
	    }
	}

}

