plugins { id("com.android.application") version "8.13.2" }
android {
    namespace = "dev.spacepro.privateprofile.qa"
    compileSdk = 35
    defaultConfig {
        applicationId = "dev.spacepro.privateprofile.qa"
        minSdk = 30
        targetSdk = 35
        versionCode = 2
        versionName = "1.1"
    }
    buildTypes { getByName("debug") { isDebuggable = true } }
}
