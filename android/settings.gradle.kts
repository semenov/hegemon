pluginManagement { repositories { google(); mavenCentral(); gradlePluginPortal() } }
dependencyResolutionManagement {
    repositoriesMode = RepositoriesMode.FAIL_ON_PROJECT_REPOS
    repositories { google(); mavenCentral() }
}
rootProject.name = "Hegemon"
// The app for Android wants Android's SDK; the window on a computer (docs/linux-app.md) is built without one too
if (System.getenv("ANDROID_HOME") != null || rootDir.resolve("local.properties").exists()) include(":app")
include(":desktop")
