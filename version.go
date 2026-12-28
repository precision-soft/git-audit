package main

import (
    "runtime/debug"
)

/* a release build sets it with -ldflags "-X main.version=vX.Y.Z" */
var version = ""

const developmentVersion = "dev"

func applicationVersion() string {
    if "" != version {
        return version
    }

    buildInfo, readOk := debug.ReadBuildInfo()
    if false == readOk {
        return developmentVersion
    }

    return moduleVersion(buildInfo.Main.Version)
}

/* go install stamps the module version; a source build without vcs stamping reads (devel) */
func moduleVersion(stamped string) string {
    if "" == stamped || "(devel)" == stamped {
        return developmentVersion
    }

    return stamped
}
