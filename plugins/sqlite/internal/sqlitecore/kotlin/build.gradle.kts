// The Kotlin of the native module sqlitecore: an Android library, which iuf
// build adds to the app's Gradle build. The build sets its SDK levels, Java
// and Kotlin, and its dependency on IUF's host library (dev.iuf), which
// brings coroutines, and its NDK and ABIs, which its C builds for.
plugins {
    id("com.android.library")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "dev.solsynth.src.islandui.iuf.plugins.sqlite.internal.sqlitecore"
    defaultConfig {
        externalNativeBuild {
            cmake {
                // SQLite's amalgamation downloads once, for every ABI. The
                // path has forward slashes, as CMake wants on Windows too.
                arguments += "-DSQLITE_DOWNLOADS=" + layout.buildDirectory.dir("sqlite").get().asFile.invariantSeparatorsPath
            }
        }
    }
    externalNativeBuild {
        cmake { path = file("src/main/c/CMakeLists.txt") }
    }
}

dependencies {
}
