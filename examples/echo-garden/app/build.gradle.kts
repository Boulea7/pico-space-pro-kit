plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.android)
}

android {
    namespace = "dev.picospace.echogarden"
    compileSdk = 35

    defaultConfig {
        ndk { abiFilters.add("arm64-v8a") }
        applicationId = "dev.picospace.echogarden"
        minSdk = 32
        targetSdk = 35
        versionCode = 5
        versionName = "1.1.3"
        testApplicationId = "dev.picospace.echogarden.smoke"
        testInstrumentationRunner = "dev.picospace.echogarden.smoke.EchoGardenSmoke"
    }

    sourceSets["main"].assets.srcDir(rootProject.file("web"))

    packaging { jniLibs { useLegacyPackaging = false } }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }

    kotlinOptions { jvmTarget = "11" }
}
