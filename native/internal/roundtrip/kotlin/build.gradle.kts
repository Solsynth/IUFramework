// The Kotlin of the native module roundtrip: an Android library, which iuf
// build adds to the app's Gradle build. The build sets its SDK levels, Java
// and Kotlin, and its dependency on IUF's host library (dev.iuf), which
// brings coroutines: add only what the implementation uses.
plugins {
    id("com.android.library")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "dev.solsynth.src.islandui.iuf.native_.internal.roundtrip"
}

dependencies {
}
