# Bau-Abbild für die Android-Apps (Bondr, Nexora-App, Hecht-Verwaltung):
# JDK 21, Android SDK 36, Build-Tools 34 bis 36. Gradle selbst kommt per Wrapper aus dem Projekt.
#   docker build -t android-bau:1 -t nexora-android:1 android/abbild
FROM eclipse-temurin:21-jdk-noble

ARG WERKZEUGE=13114758
ENV ANDROID_HOME=/opt/android-sdk \
    ANDROID_SDK_ROOT=/opt/android-sdk \
    PATH=/opt/android-sdk/cmdline-tools/latest/bin:/opt/android-sdk/platform-tools:$PATH

RUN apt-get update \
 && apt-get install -y --no-install-recommends unzip git ca-certificates curl \
 && rm -rf /var/lib/apt/lists/* \
 && mkdir -p $ANDROID_HOME/cmdline-tools \
 && curl -fsSL -o /tmp/werkzeuge.zip https://dl.google.com/android/repository/commandlinetools-linux-${WERKZEUGE}_latest.zip \
 && unzip -q /tmp/werkzeuge.zip -d $ANDROID_HOME/cmdline-tools \
 && mv $ANDROID_HOME/cmdline-tools/cmdline-tools $ANDROID_HOME/cmdline-tools/latest \
 && rm /tmp/werkzeuge.zip \
 && yes | sdkmanager --licenses > /dev/null \
 && sdkmanager "platform-tools" "platforms;android-36" "build-tools;34.0.0" "build-tools;35.0.0" "build-tools;36.0.0" > /dev/null \
 && chmod -R a+rX $ANDROID_HOME

WORKDIR /build
