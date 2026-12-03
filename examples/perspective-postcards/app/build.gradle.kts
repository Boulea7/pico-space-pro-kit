plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
}

android {
    namespace = "dev.picospace.postcards"
    compileSdk = 35

    defaultConfig {
        applicationId = "dev.picospace.postcards"
        ndk { abiFilters.add("arm64-v8a") }
        minSdk = 32
        targetSdk = 35
        versionCode = 1
        versionName = "1.0"
        testInstrumentationRunner = "dev.picospace.postcards.PostcardSmokeRunner"
    }

    packaging { jniLibs { useLegacyPackaging = false } }

    sourceSets["main"].assets.srcDirs(rootProject.file("web"), rootProject.file("licenses"))

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }

    kotlinOptions { jvmTarget = "11" }
}
