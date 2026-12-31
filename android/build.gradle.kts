// The versions and why these: docs/android.md, "Which technology". The Android plugin has Kotlin inside; only Compose's is added.
plugins {
    id("com.android.application") version "9.5.3" apply false
    id("org.jetbrains.kotlin.plugin.compose") version "2.5.0" apply false
}
