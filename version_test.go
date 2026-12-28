package main

import (
    "testing"
)

func TestModuleVersionKeepsTheVersionGoInstallStamps(t *testing.T) {
    if "v1.4.0" != moduleVersion("v1.4.0") {
        t.Fatalf("expected v1.4.0, got %q", moduleVersion("v1.4.0"))
    }
}

func TestModuleVersionReadsAnUnstampedBuildAsDev(t *testing.T) {
    for _, stamped := range []string{"", "(devel)"} {
        if developmentVersion != moduleVersion(stamped) {
            t.Fatalf("expected %q for %q, got %q", developmentVersion, stamped, moduleVersion(stamped))
        }
    }
}

func TestApplicationVersionPrefersTheLinkedVersion(t *testing.T) {
    previous := version
    t.Cleanup(func() { version = previous })

    version = "v9.9.9"

    if "v9.9.9" != applicationVersion() {
        t.Fatalf("expected v9.9.9, got %q", applicationVersion())
    }
}
