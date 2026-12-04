plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

val webAssets = layout.buildDirectory.dir("generated/courierAssets")
val stageGame by tasks.registering(Sync::class) {
    val web = rootProject.file("../web")
    from(web) {
        into("orbit")
        exclude("assets/*.py")
    }
    from(rootProject.files("../ASSET_CREDITS.md", "../../../LICENSE", "NEON-LICENSE.txt")) {
        into("orbit/notices")
    }
    into(webAssets)
    doFirst { require(web.resolve("index.html").isFile) { "Missing Orbit Courier web entry" } }
}

android {
    namespace = "dev.spacepro.orbitcourier"
    compileSdk = 35

    defaultConfig {
        applicationId = "dev.spacepro.orbitcourier"
        minSdk = 32
        targetSdk = 35
        ndk { abiFilters.add("arm64-v8a") }
        versionCode = 3
        versionName = "1.2"
        testInstrumentationRunner = "dev.spacepro.orbitcourier.OrbitSmokeRunner"
    }
    sourceSets.getByName("main").assets.srcDir(webAssets)
    packaging { jniLibs { useLegacyPackaging = false } }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }
    kotlinOptions { jvmTarget = "11" }
}

tasks.named("preBuild") { dependsOn(stageGame) }

dependencies { testImplementation("junit:junit:4.13.2") }
