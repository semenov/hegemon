import groovy.json.JsonSlurper

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.plugin.compose")
    id("org.jetbrains.kotlin.plugin.serialization")
}

android {
    namespace = "ai.semenov.hegemon"
    compileSdk { version = release(37) { minorApiLevel = 2 } } // the libraries want it
    defaultConfig {
        applicationId = "ai.semenov.hegemon" // as on the iPhone; it can never change
        // -Ptrial: one that stands beside the real app on somebody's own phone, with nothing of its data (docs/android.md, On a real phone)
        if (providers.gradleProperty("trial").isPresent) applicationIdSuffix = ".trial"
        minSdk = 29 // Android 10
        targetSdk = 36 // 37 has to ask before it touches the home network: then ACCESS_LOCAL_NETWORK goes into the manifest, the rest is there (docs/android.md, Directly)
        versionName = providers.gradleProperty("appVersion").getOrElse("0.1.2") // here for each release by hand; the property is for trials (tools/android-update.py)
        versionCode = versionName!!.split('.').fold(0) { n, part -> n * 1000 + part.toInt() } // 0.1.0 is 1000: Android puts only a higher one over it
        // One that people get, with our key put on it afterwards (tools/android-release.py): only that one may put a newer one in its place
        buildConfigField("boolean", "RELEASED", providers.gradleProperty("released").isPresent.toString())
        // Our Firebase project, for the notifications (docs/android.md): four names out of the file it gives for this app, none of them a secret.
        // Without the file the app is built all the same and gets no notifications.
        val google = file("google-services.json").takeIf { it.exists() }?.let { JsonSlurper().parse(it) as Map<*, *> }
        val project = google?.get("project_info") as Map<*, *>?
        val client = (google?.get("client") as List<*>?)?.map { it as Map<*, *> }?.first { c -> ((c["client_info"] as Map<*, *>)["android_client_info"] as Map<*, *>)["package_name"] == applicationId }
        for ((name, value) in mapOf("GOOGLE_PROJECT" to project?.get("project_id"), "GOOGLE_SENDER" to project?.get("project_number"),
            "GOOGLE_APP" to (client?.get("client_info") as Map<*, *>?)?.get("mobilesdk_app_id"), "GOOGLE_KEY" to ((client?.get("api_key") as List<*>?)?.first() as Map<*, *>?)?.get("current_key")))
            buildConfigField("String", name, "\"${value ?: ""}\"")
    }
    // The code that has nothing of Android in it, the window on a computer is built of it too (docs/linux-app.md)
    sourceSets.getByName("main").kotlin.directories.add("../shared/kotlin")
    sourceSets.getByName("main").resources.directories.add("../shared/resources")
    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "keep.txt")
            signingConfig = signingConfigs.getByName("debug") // for ourselves; ours is put on by tools/android-release.py, so no build ever touches the key
        }
        // The small, fast build with the recorded chats in it (DemoActivity): frames are measured in this one, a debug build is several times slower
        create("measure") {
            initWith(getByName("release"))
            matchingFallbacks += "release"
        }
    }
    buildFeatures { compose = true; buildConfig = true }
    // Speech on the phone (docs/android-dictation.md, On the phone itself): only 64-bit ARM manages it, the others dictate through the computer. Compressed
    // in the APK: 7 MB instead of 19. Not by abiFilters: a 32-bit phone could not install the app then.
    packaging.jniLibs { useLegacyPackaging = true; for (abi in listOf("armeabi-v7a", "x86", "x86_64")) excludes += "lib/$abi/libonnxruntime*.so" }
    // What only shows and measures the chat with recorded messages: never in what people get
    for (name in listOf("debug", "measure")) sourceSets.getByName(name) {
        kotlin.directories.add("src/demo/kotlin")
        if (name == "measure") manifest.srcFile("src/demo/AndroidManifest.xml") // the debug one has the line in its own
        assets.directories.addAll(listOf("src/demo/assets", "../../protocol"))
    }
    testOptions.unitTests.all {
        it.systemProperty("backend", rootDir.resolve("../backend").path)
        it.systemProperty("protocol", rootDir.resolve("../protocol").path)
        it.inputs.dir(rootDir.resolve("../protocol")).withPathSensitivity(PathSensitivity.RELATIVE) // else a changed example isn't tried
    }
}

/** What both apps share isn't copied into git: the fonts lie with the iPhone's app, the server's texts in Russian and all of them in the other languages with the server. */
abstract class Shared : DefaultTask() {
    @get:InputDirectory @get:PathSensitive(PathSensitivity.RELATIVE) abstract val fonts: DirectoryProperty
    @get:InputFile @get:PathSensitive(PathSensitivity.NAME_ONLY) abstract val texts: RegularFileProperty
    @get:InputDirectory @get:PathSensitive(PathSensitivity.RELATIVE) abstract val words: DirectoryProperty
    @get:OutputDirectory abstract val res: DirectoryProperty
    @get:OutputDirectory abstract val assets: DirectoryProperty

    @TaskAction fun copy() {
        val font = res.get().dir("font").asFile.apply { deleteRecursively(); mkdirs() }
        // A resource's name has only small letters: Exo2-SemiBold.ttf is R.font.exo2_semibold
        fonts.get().asFile.listFiles { f -> f.extension == "ttf" }!!.forEach { it.copyTo(font.resolve(it.name.lowercase().replace('-', '_'))) }
        texts.get().asFile.copyTo(assets.get().asFile.resolve("russian.json"), overwrite = true)
        words.get().asFile.listFiles { f -> "-" in f.name }!!.forEach { it.copyTo(assets.get().asFile.resolve(it.name), overwrite = true) }
    }
}

androidComponents.onVariants { variant ->
    val shared = tasks.register<Shared>("shared" + variant.name.replaceFirstChar { it.uppercase() }) {
        fonts = rootDir.resolve("../ios/Hegemon/Fonts")
        texts = rootDir.resolve("../backend/russian.json")
        words = rootDir.resolve("../backend/words")
    }
    variant.sources.res?.addGeneratedSourceDirectory(shared, Shared::res)
    variant.sources.assets?.addGeneratedSourceDirectory(shared, Shared::assets)
}

dependencies {
    implementation(platform("androidx.compose:compose-bom:2026.12.00"))
    implementation("androidx.compose.material3:material3")
    implementation("androidx.activity:activity-compose:1.13.1")
    implementation("androidx.navigation3:navigation3-runtime:1.2.2") // the pages, with the system's own way back
    implementation("androidx.navigation3:navigation3-ui:1.2.2")
    implementation("androidx.webkit:webkit:1.18.0") // a site of the computer's in a web view, through a proxy of ours
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.13.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.11.0")
    implementation("com.squareup.okhttp3:okhttp:5.5.1")
    implementation("org.bouncycastle:bcprov-jdk18on:1.87") // the light classes only, no provider: X25519 (Android's own from 13) and P-256's points
    // The QR code: no Google services in either
    implementation("androidx.camera:camera-camera2:1.7.0")
    implementation("androidx.camera:camera-lifecycle:1.7.0")
    implementation("androidx.camera:camera-view:1.7.0")
    implementation("com.google.zxing:core:3.6.0")
    implementation("com.google.firebase:firebase-messaging:26.0.3") // notifications; nothing of Google Analytics comes with it
    implementation("com.microsoft.onnxruntime:onnxruntime-android:1.23.2") // speech on the phone; not 1.29 or later: Microsoft's telemetry is in those (docs/android-dictation.md)
    testImplementation("org.jetbrains.kotlinx:kotlinx-coroutines-test:1.11.0")
    testImplementation("junit:junit:4.13.2")
}
