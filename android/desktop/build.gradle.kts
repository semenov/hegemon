import org.gradle.api.artifacts.component.ModuleComponentIdentifier

// Lunokod's window on a computer: docs/linux-app.md. The screens and all behind them are the app's for Android (shared/kotlin), here is what a computer has instead of Android.
plugins {
    id("org.jetbrains.kotlin.jvm")
    id("org.jetbrains.compose")
    id("org.jetbrains.kotlin.plugin.compose")
    id("org.jetbrains.kotlin.plugin.serialization")
}

version = providers.gradleProperty("appVersion").getOrElse("0.1.2") // here for each release by hand; -PappVersion for a trial

kotlin { jvmToolchain(21) }

/** What Android's build makes for the app there: the same names (`BuildConfig`). */
abstract class Config : DefaultTask() {
    @get:Input abstract val number: Property<String>
    @get:Input abstract val released: Property<Boolean>
    @get:Input abstract val key: Property<String>
    @get:OutputDirectory abstract val out: DirectoryProperty
    @TaskAction fun write() = out.get().asFile.resolve("BuildConfig.kt").writeText("""
        package ai.semenov.hegemon

        object BuildConfig {
            const val VERSION_NAME = "${number.get()}"
            /** One that people get: only that one may put a newer one in its place, and none of the doors for trials are in it. */
            const val RELEASED = ${released.get()}
            const val DEBUG = ${!released.get()}
            /** What releases are signed with, its public half: the server's own (backend/release.go). */
            const val RELEASE_KEY = "${key.get()}"
        }
    """.trimIndent() + "\n")
}
val config = tasks.register<Config>("config") {
    number = project.version.toString()
    released = providers.gradleProperty("released").isPresent
    key = providers.gradleProperty("releaseKey").orElse(providers.fileContents(rootProject.layout.projectDirectory.file("../backend/release.go")).asText.map { Regex("releaseKey = \"([^\"]+)\"").find(it)!!.groupValues[1] }) // another for a trial
    out = layout.buildDirectory.dir("generated/config")
}

/** What the apps share isn't copied into git: the iPhone's fonts and icon, the server's texts and translations (app/build.gradle.kts has the same). */
val shared = tasks.register<Sync>("shared") {
    from(rootDir.resolve("../ios/Hegemon/Fonts")) { include("*.ttf"); into("fonts") }
    from(rootDir.resolve("../backend/russian.json")) { into("words") }
    from(rootDir.resolve("../backend/words")) { include("*-*.json"); into("words") }
    from("package/icon.png")
    into(layout.buildDirectory.dir("generated/shared"))
}

sourceSets.main {
    kotlin.srcDir("../shared/kotlin")
    kotlin.srcDir(config)
    resources.srcDir(shared)
    resources.srcDir("../shared/resources")
}

/** Which computer it's built for, "linux-arm64", "linux-x64", "macos-arm64": this one, or -Pfor. The window is drawn by a library of each system's own. */
val target = providers.gradleProperty("for").getOrElse(
    (if (System.getProperty("os.name").startsWith("Mac")) "macos" else if (System.getProperty("os.name").startsWith("Win")) "windows" else "linux") + "-" + (if (System.getProperty("os.arch") in listOf("aarch64", "arm64")) "arm64" else "x64"))

dependencies {
    implementation("org.jetbrains.compose.desktop:desktop-jvm-$target:1.13.0")
    implementation("org.jetbrains.compose.foundation:foundation:1.13.0")
    implementation("org.jetbrains.compose.material3:material3:1.13.0")
    implementation("org.jetbrains.androidx.navigation3:navigation3-ui:1.2.0")
    implementation("org.jetbrains.androidx.lifecycle:lifecycle-runtime-compose:2.11.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.13.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-swing:1.11.0")
    implementation("com.squareup.okhttp3:okhttp:5.5.1")
    implementation("org.bouncycastle:bcprov-jdk18on:1.87")
    implementation("com.google.zxing:core:3.6.0") // draws the code for another device
    implementation("com.github.hypfvieh:dbus-java-core:5.2.2") // notifications and the icon in the panel, on Linux; all Java
    implementation("com.github.hypfvieh:dbus-java-transport-native-unixsocket:5.2.2")
    implementation("com.microsoft.onnxruntime:onnxruntime:1.23.2") // speech; the same as Android's, and not newer for the same reason
    implementation("org.apache.pdfbox:pdfbox:3.0.8") // draws a PDF; all Java too, so the same for each processor
    runtimeOnly("org.apache.pdfbox:jbig2-imageio:3.0.5") // scanned ones often have their pages packed so
    runtimeOnly("org.slf4j:slf4j-nop:2.0.17") // else it says on every start that it has nowhere to log
    testImplementation("junit:junit:4.13.2")
}

compose.desktop.application { mainClass = "ai.semenov.hegemon.MainKt" }

/** The window as a folder: lib/, a command that starts it with the Java there is, and what the package needs. tools/linux-release.py makes a package of it, with a Java of its own. */
// Speech comes for five systems in one jar, 75 MB: only its classes go into lib/, and this system's library beside them, ready to be loaded
val speech = configurations.runtimeClasspath.map { c -> c.files.single { it.name.startsWith("onnxruntime-") } }
val speechClasses = tasks.register<Jar>("speechClasses") { archiveBaseName = "onnxruntime-classes"; from(speech.map(::zipTree)) { exclude("ai/onnxruntime/native/**", "META-INF/MANIFEST.MF") } }
val window = tasks.register<Sync>("window") {
    into("lib") { from(tasks.jar, speechClasses) }
    into("speech") { from(speech.map(::zipTree)) { val own = target.replace("macos", "osx").replace("windows", "win").replace("arm64", "aarch64"); include("ai/onnxruntime/native/$own/*.*"); exclude("**/*.dSYM"); eachFile { path = "speech/$name" }; includeEmptyDirs = false } }
    // Google's libraries and JetBrains' of the same name have files of the same name: the group goes before it
    for (a in configurations.runtimeClasspath.get().incoming.artifacts.resolvedArtifacts.get()) (a.id.componentIdentifier as? ModuleComponentIdentifier)?.takeIf { it.group != "com.microsoft.onnxruntime" }?.let { m ->
        into("lib") { from(a.file) { rename { "${m.group}.$it" } } }
    }
    from("package") { filePermissions { unix("755") }; include("lunokod", "install", "renew") }
    from("package") { include("lunokod.desktop", "icon.png") }
    from(resources.text.fromString("${project.version}\n")) { rename { "version" } }
    into(layout.buildDirectory.dir("window/$target"))
    duplicatesStrategy = DuplicatesStrategy.FAIL
}
