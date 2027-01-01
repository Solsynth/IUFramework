// IUF's Android host: the `iuf` library (the bridge to Go, the views,
// the web view, native modules' runtime), `app`, the shell app iuf build
// makes for each app, and the app's native modules' Kotlin.
pluginManagement {
    repositories {
        google()
        mavenCentral()
        gradlePluginPortal()
    }
}
dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        mavenCentral()
        // LiveKit's AudioSwitch dependency is published on JitPack only.
        maven("https://jitpack.io")
    }
}
rootProject.name = "iuf-android"
include(":iuf", ":app")

// The Kotlin of the app's native modules, a Gradle library each, which
// iuf build names (iufNativeModules: name|directory|the modules it uses,
// by comma).
providers.gradleProperty("iufNativeModules").orNull?.split(',')?.filter { it.isNotEmpty() }?.forEach {
    val (name, dir) = it.split('|')
    include(":$name")
    project(":$name").projectDir = file(dir)
}
