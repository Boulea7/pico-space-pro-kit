plugins { id("com.android.application") version "8.13.2" }
android {
    namespace = "dev.picospace.echogarden.smoke"
    compileSdk = 35
    defaultConfig {
        ndk { abiFilters.add("arm64-v8a") }
        applicationId = "dev.picospace.echogarden.smoke"
        minSdk = 32
        targetSdk = 35
        versionCode = 1
        versionName = "1.0"
    }
    packaging { jniLibs { useLegacyPackaging = false } }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }
}
