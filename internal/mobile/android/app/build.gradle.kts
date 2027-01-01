// The shell app around an IUF app. iuf build passes the app's ID, name,
// version, signing key, its Go library for each ABI, its manifest and its
// resources.
import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

fun prop(name: String) = providers.gradleProperty(name).orNull

android {
    namespace = "dev.iuf.app"
    compileSdk = 36
    defaultConfig {
        applicationId = prop("iufApplicationId") ?: "dev.iuf.app"
        minSdk = (prop("iufMinSdk") ?: "26").toInt()
        targetSdk = 36
        versionCode = (prop("iufVersionCode") ?: "1").toInt()
        versionName = prop("iufVersionName") ?: "1.0"
        manifestPlaceholders["iufAppName"] = prop("iufAppName") ?: "IUF"
        manifestPlaceholders["iufIcon"] = prop("iufIcon") ?: "@android:drawable/sym_def_app_icon"
        // The ABIs Go was built for: a native module's prebuilt libraries
        // of another stay out of the APK (android.abis). A split build sets
        // its own abi filters instead, which AGP refuses beside ndk filters.
        prop("iufAbis")?.let {
            if (prop("iufSplitAbis") != "true") {
                ndk { abiFilters += it.split(',').filter { a -> a.isNotEmpty() } }
            }
        }
    }
    // A build for several ABIs splits the APK by ABI, as Google Play does for
    // its bundle, so each APK carries one ABI's native libraries; one ABI
    // keeps the single APK. The AAB still carries every ABI for Play.
    if (prop("iufSplitAbis") == "true") {
        splits {
            abi {
                isEnable = true
                reset()
                include(*(prop("iufAbis") ?: "").split(',').filter { it.isNotEmpty() }.toTypedArray())
                isUniversalApk = false
            }
        }
    }
    signingConfigs {
        create("release") {
            prop("iufKeystore")?.let {
                storeFile = file(it)
                storePassword = prop("iufKeystorePassword")
                keyAlias = prop("iufKeyAlias")
                keyPassword = prop("iufKeyPassword") ?: prop("iufKeystorePassword")
            }
        }
        // android.v1Signing: the JAR signature too, which AGP leaves out
        // from minSdk 24, with the release key and the debug key alike.
        if (prop("iufV1Signing") == "true") configureEach { enableV1Signing = true }
    }
    buildTypes {
        release {
            isMinifyEnabled = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            // Go's libraries are stripped; its stack traces need no symbols.
            ndk { debugSymbolLevel = "NONE" }
            signingConfig = if (prop("iufKeystore") != null) signingConfigs.getByName("release") else signingConfigs.getByName("debug")
            // iuf build -debug: run-as and a debugger reach the app, signed
            // as a release, so that it can update one installed.
            isDebuggable = prop("iufDebuggable") == "true"
        }
    }
    sourceSets {
        getByName("main") {
            prop("iufJniLibs")?.let { jniLibs.srcDir(it) }
            prop("iufAssets")?.let { assets.srcDir(it) }
            prop("iufRes")?.let { res.srcDir(it) }
            prop("iufManifest")?.let { manifest.srcFile(it) }
        }
    }
    // Native libraries stay in the APK, uncompressed, unless the app sets
    // android.extractNativeLibs, for an executable it ships as lib<name>.so:
    // then they are compressed and the installer extracts them to
    // nativeLibraryDir, the one place the app may exec them from. AGP writes
    // android:extractNativeLibs into the manifest from this.
    packaging {
        jniLibs {
            useLegacyPackaging = prop("iufExtractNativeLibs") == "true"
            // Splits set their own ABI filters, which AGP refuses beside ndk
            // abiFilters, so keep other ABIs' dependency libraries out here too;
            // otherwise the AAB carries an ABI Go was not built for.
            val abis = (prop("iufAbis") ?: "").split(',').filter { it.isNotEmpty() }
            if (abis.isNotEmpty()) {
                for (abi in listOf("armeabi", "armeabi-v7a", "arm64-v8a", "x86", "x86_64", "mips", "mips64", "riscv64")) {
                    if (abi !in abis) excludes += "lib/$abi/**"
                }
            }
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

// Java 17 bytecode from whichever JDK runs Gradle, 17 or later, with no
// toolchain of its own to find or download.
kotlin { compilerOptions { jvmTarget.set(JvmTarget.JVM_17) } }

dependencies {
    implementation(project(":iuf"))
    // The app's native modules' Kotlin (settings.gradle.kts).
    providers.gradleProperty("iufNativeModules").orNull?.split(',')?.filter { it.isNotEmpty() }?.forEach {
        implementation(project(":" + it.substringBefore('|')))
    }
}
