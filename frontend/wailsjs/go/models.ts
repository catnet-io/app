export namespace diff {
	
	export class Change {
	    status: string;
	    host: inventory.Host;
	    opened: inventory.Service[];
	    closed: inventory.Service[];
	
	    static createFrom(source: any = {}) {
	        return new Change(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.host = this.convertValues(source["host"], inventory.Host);
	        this.opened = this.convertValues(source["opened"], inventory.Service);
	        this.closed = this.convertValues(source["closed"], inventory.Service);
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

export namespace handlers {
	
	export class HostCheck {
	    time: string;
	    pings: boolean;
	    services: inventory.Service[];
	
	    static createFrom(source: any = {}) {
	        return new HostCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.pings = source["pings"];
	        this.services = this.convertValues(source["services"], inventory.Service);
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
	export class Network {
	    interface: string;
	    cidr: string;
	    ip: string;
	
	    static createFrom(source: any = {}) {
	        return new Network(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.interface = source["interface"];
	        this.cidr = source["cidr"];
	        this.ip = source["ip"];
	    }
	}
	export class PortLists {
	    quick: number[];
	    common: number[];
	
	    static createFrom(source: any = {}) {
	        return new PortLists(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quick = source["quick"];
	        this.common = source["common"];
	    }
	}
	export class ScanDetails {
	    summary: store.ScanSummary;
	    hosts: inventory.Host[];
	    compared_to?: store.ScanSummary;
	    changes: diff.Change[];
	
	    static createFrom(source: any = {}) {
	        return new ScanDetails(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = this.convertValues(source["summary"], store.ScanSummary);
	        this.hosts = this.convertValues(source["hosts"], inventory.Host);
	        this.compared_to = this.convertValues(source["compared_to"], store.ScanSummary);
	        this.changes = this.convertValues(source["changes"], diff.Change);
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

export namespace inventory {
	
	export class Service {
	    port: number;
	    name: string;
	    sensitive: string;
	
	    static createFrom(source: any = {}) {
	        return new Service(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.port = source["port"];
	        this.name = source["name"];
	        this.sensitive = source["sensitive"];
	    }
	}
	export class Host {
	    ip: string;
	    hostname: string;
	    mac: string;
	    vendor: string;
	    services: Service[];
	
	    static createFrom(source: any = {}) {
	        return new Host(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.hostname = source["hostname"];
	        this.mac = source["mac"];
	        this.vendor = source["vendor"];
	        this.services = this.convertValues(source["services"], Service);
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

export namespace profile {
	
	export class ScanProfile {
	    default_ports: number[];
	    concurrency: number;
	    timeout_ms: number;
	
	    static createFrom(source: any = {}) {
	        return new ScanProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.default_ports = source["default_ports"];
	        this.concurrency = source["concurrency"];
	        this.timeout_ms = source["timeout_ms"];
	    }
	}

}

export namespace store {
	
	export class ProfileSummary {
	    id: number;
	    name: string;
	    profile: profile.ScanProfile;
	
	    static createFrom(source: any = {}) {
	        return new ProfileSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.profile = this.convertValues(source["profile"], profile.ScanProfile);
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
	export class ScanSummary {
	    id: number;
	    start_time: string;
	    end_time: string;
	    target: string;
	    total_hosts: number;
	    scanned_hosts: number;
	    alive_hosts: number;
	    ports: number[];
	
	    static createFrom(source: any = {}) {
	        return new ScanSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.start_time = source["start_time"];
	        this.end_time = source["end_time"];
	        this.target = source["target"];
	        this.total_hosts = source["total_hosts"];
	        this.scanned_hosts = source["scanned_hosts"];
	        this.alive_hosts = source["alive_hosts"];
	        this.ports = source["ports"];
	    }
	}

}

