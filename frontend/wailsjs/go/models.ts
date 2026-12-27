export namespace ai {

	export class ModelConfig {
	    ProviderID: string;
	    ModelID: string;
	    DisplayName: string;
	    CapabilitiesJSON: string;
	    Enabled: boolean;

	    static createFrom(source: any = {}) {
	        return new ModelConfig(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ProviderID = source["ProviderID"];
	        this.ModelID = source["ModelID"];
	        this.DisplayName = source["DisplayName"];
	        this.CapabilitiesJSON = source["CapabilitiesJSON"];
	        this.Enabled = source["Enabled"];
	    }
	}
	export class ProviderConfig {
	    ID: string;
	    Name: string;
	    ProviderType: string;
	    BaseURL: string;
	    APIMode: string;
	    CredentialRef: string;
	    Enabled: boolean;
	    ConfigJSON: string;

	    static createFrom(source: any = {}) {
	        return new ProviderConfig(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Name = source["Name"];
	        this.ProviderType = source["ProviderType"];
	        this.BaseURL = source["BaseURL"];
	        this.APIMode = source["APIMode"];
	        this.CredentialRef = source["CredentialRef"];
	        this.Enabled = source["Enabled"];
	        this.ConfigJSON = source["ConfigJSON"];
	    }
	}

}

export namespace main {

	export class SettingDTO {
	    key: string;
	    valueJson: string;
	    valueType: string;
	    createdAt: string;
	    updatedAt: string;

	    static createFrom(source: any = {}) {
	        return new SettingDTO(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.valueJson = source["valueJson"];
	        this.valueType = source["valueType"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}

}

export namespace plugins {

	export class Record {
	    PluginID: string;
	    Version: string;
	    InstallPath: string;
	    ContentHash: string;
	    ManifestJSON: string;
	    Enabled: boolean;
	    InstalledAt: string;
	    UpdatedAt: string;

	    static createFrom(source: any = {}) {
	        return new Record(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.PluginID = source["PluginID"];
	        this.Version = source["Version"];
	        this.InstallPath = source["InstallPath"];
	        this.ContentHash = source["ContentHash"];
	        this.ManifestJSON = source["ManifestJSON"];
	        this.Enabled = source["Enabled"];
	        this.InstalledAt = source["InstalledAt"];
	        this.UpdatedAt = source["UpdatedAt"];
	    }
	}

}

