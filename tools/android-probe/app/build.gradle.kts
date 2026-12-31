plugins { id("com.android.application"); id("org.jetbrains.kotlin.plugin.compose") }
android {
  namespace = "probe"; compileSdk { version = release(37) { minorApiLevel = 2 } }
  defaultConfig { applicationId = "probe.androidplan"; minSdk = 26; targetSdk = 36; versionCode = 1; ndk { abiFilters += "arm64-v8a" } }
  buildTypes { release { isMinifyEnabled = true; proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "keep.pro"); signingConfig = signingConfigs.getByName("debug"); isProfileable = true } }
  buildFeatures { compose = true }
}
dependencies {
  implementation(platform("androidx.compose:compose-bom:2026.12.00"))
  implementation("androidx.compose.material3:material3"); implementation("androidx.activity:activity-compose:1.13.1")
  implementation("org.bouncycastle:bcprov-jdk18on:1.87"); implementation("com.microsoft.onnxruntime:onnxruntime-android:1.32.0")
}
