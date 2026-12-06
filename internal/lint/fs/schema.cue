package fsschema

#FsCheck: {
	mustExist?:    [...string]
	mustNotExist?: [...string]
	globsMatch?:   [...string]
	closedDirs?: [string]: {
		ext?: string
		declared: [...string]
	}
}
