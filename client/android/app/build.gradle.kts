import com.android.build.api.variant.BuildConfigField
import groovy.json.JsonSlurper
import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.plugin.compose")
    // The Flutter Gradle Plugin must be applied after the Android and Kotlin Gradle plugins.
    id("dev.flutter.flutter-gradle-plugin")
}

val signingPropertiesFile = rootProject.file("signing.properties")

// Release builds of stg require the credentials, so fail up front instead of
// building for minutes first. No other build runs this task.
tasks.matching { it.name == "preStgReleaseBuild" }.configureEach {
    doFirst {
        if (!signingPropertiesFile.exists()) {
            throw GradleException("$signingPropertiesFile not found, which is required in release builds of stg.")
        }
    }
}

val signingProperties = Properties().apply {
    if (signingPropertiesFile.exists()) {
        signingPropertiesFile.inputStream().use { load(it) }
    }
}

fun resolveSigningProperty(key: String): String {
    return signingProperties.getProperty(key)
        ?: throw GradleException("Signing property '$key' is missing.")
}

dependencies {
    // Jetpack Compose (share sheet activity UI). BOM pins all androidx.compose.* versions.
    val composeBom = platform("androidx.compose:compose-bom:2026.06.00")
    implementation(composeBom)
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.ui:ui-tooling-preview")
    debugImplementation("androidx.compose.ui:ui-tooling")
    implementation("androidx.activity:activity-compose")

    // Key-value storage backing SecureStorage.
    implementation("androidx.datastore:datastore-preferences:1.2.1")
}

android {
    namespace = "dev.norelease.paperdoll"
    compileSdk = flutter.compileSdkVersion
    ndkVersion = flutter.ndkVersion

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    defaultConfig {
        applicationId = "dev.norelease.paperdoll"
        minSdk = flutter.minSdkVersion
        targetSdk = flutter.targetSdkVersion
        versionCode = flutter.versionCode
        versionName = flutter.versionName

        // The launcher activity's class.
        manifestPlaceholders["mainActivity"] = ".MainActivity"
    }

    signingConfigs {
        create("release") {
            // Left unconfigured when signing.properties is missing so that other builds still configure.
            if (signingPropertiesFile.exists()) {
                storeFile = file(resolveSigningProperty("keystore.path"))
                storePassword = resolveSigningProperty("keystore.storePassword")
                keyAlias = resolveSigningProperty("keystore.keyAlias")
                keyPassword = resolveSigningProperty("keystore.keyPassword")
            }
        }
    }

    // These signing configs apply to release builds only, because the debug and
    // profile build types have their own, which takes precedence.
    flavorDimensions += "env"
    productFlavors {
        create("stg") {
            dimension = "env"
            // The only flavor that is distributed to testers.
            signingConfig = signingConfigs.getByName("release")
        }
        create("dev") {
            dimension = "env"
            signingConfig = signingConfigs.getByName("debug")
        }
        create("e2e") {
            dimension = "env"
            signingConfig = signingConfigs.getByName("debug")
            manifestPlaceholders["mainActivity"] = ".E2EMainActivity"
        }
    }
}

androidComponents {
    onVariants { variant ->
        val envFile = rootProject.file("../.env.${variant.flavorName}.json")
        val apiBaseUrl = provider {
            if (!envFile.exists()) {
                throw GradleException("${envFile.name} not found.")
            }
            val env = JsonSlurper().parse(envFile) as Map<*, *>
            val url = (env["API_BASE_URL"] as? String)?.trim()?.takeIf { it.isNotEmpty() }
                ?: throw GradleException("API_BASE_URL in ${envFile.name} is missing or empty.")
            // Base URL for the native reading-list POST
            BuildConfigField("String", "\"$url\"", null)
        }
        variant.buildConfigFields!!.put("API_BASE_URL", apiBaseUrl)
    }
}

kotlin {
    compilerOptions {
        jvmTarget = org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17
    }
}

flutter {
    source = "../.."
}
