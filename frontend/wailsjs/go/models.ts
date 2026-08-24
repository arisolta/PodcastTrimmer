export namespace audio {
	
	export class AudioInfo {
	    path: string;
	    filename: string;
	    duration: number;
	    sample_rate: number;
	    channels: number;
	    format: string;
	    bitrate: number;
	    size_bytes: number;
	
	    static createFrom(source: any = {}) {
	        return new AudioInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.filename = source["filename"];
	        this.duration = source["duration"];
	        this.sample_rate = source["sample_rate"];
	        this.channels = source["channels"];
	        this.format = source["format"];
	        this.bitrate = source["bitrate"];
	        this.size_bytes = source["size_bytes"];
	    }
	}

}

export namespace trimmer {
	
	export class ProcessOptions {
	    input_path: string;
	    output_path: string;
	    min_silence_len_ms: number;
	    padding_ms: number;
	    crossfade_ms: number;
	    vad_sensitivity: number;
	    dry_run: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ProcessOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.input_path = source["input_path"];
	        this.output_path = source["output_path"];
	        this.min_silence_len_ms = source["min_silence_len_ms"];
	        this.padding_ms = source["padding_ms"];
	        this.crossfade_ms = source["crossfade_ms"];
	        this.vad_sensitivity = source["vad_sensitivity"];
	        this.dry_run = source["dry_run"];
	    }
	}
	export class ProcessResult {
	    input_path: string;
	    output_path: string;
	    original_duration: number;
	    output_duration: number;
	    time_removed: number;
	    percent_removed: number;
	    gaps_reshaped: number;
	    speech_segments_count: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcessResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.input_path = source["input_path"];
	        this.output_path = source["output_path"];
	        this.original_duration = source["original_duration"];
	        this.output_duration = source["output_duration"];
	        this.time_removed = source["time_removed"];
	        this.percent_removed = source["percent_removed"];
	        this.gaps_reshaped = source["gaps_reshaped"];
	        this.speech_segments_count = source["speech_segments_count"];
	    }
	}

}

