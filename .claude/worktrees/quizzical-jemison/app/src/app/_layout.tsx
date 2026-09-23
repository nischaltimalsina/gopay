import React, { useEffect, useState } from 'react';
import { View, Text, StyleSheet, Pressable, StatusBar } from 'react-native';
import { Tabs } from 'expo-router';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { colors } from '@/theme/colors';
import { fontSize, spacing, radius } from '@/theme/spacing';
import { useAuth } from '@/hooks/useAuth';

function AuthGate({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, loading, authenticate, authEnabled } = useAuth();

  useEffect(() => {
    if (!loading && authEnabled && !isAuthenticated) {
      authenticate();
    }
  }, [loading, authEnabled, isAuthenticated, authenticate]);

  if (loading) {
    return (
      <View style={styles.authContainer}>
        <Text style={styles.authText}>Loading...</Text>
      </View>
    );
  }

  if (authEnabled && !isAuthenticated) {
    return (
      <View style={styles.authContainer}>
        <Text style={styles.lockIcon}>🔒</Text>
        <Text style={styles.authTitle}>GoPay is Locked</Text>
        <Text style={styles.authSubtitle}>Authenticate to continue</Text>
        <Pressable onPress={authenticate} style={styles.authBtn}>
          <Text style={styles.authBtnText}>Unlock</Text>
        </Pressable>
      </View>
    );
  }

  return <>{children}</>;
}

export default function RootLayout() {
  return (
    <SafeAreaProvider>
      <StatusBar barStyle="light-content" backgroundColor={colors.background} />
      <AuthGate>
        <Tabs
          screenOptions={{
            headerStyle: { backgroundColor: colors.background },
            headerTintColor: colors.text,
            headerTitleStyle: { fontWeight: '700' },
            tabBarStyle: {
              backgroundColor: colors.surface,
              borderTopColor: colors.border,
              borderTopWidth: StyleSheet.hairlineWidth,
              paddingBottom: 4,
              height: 60,
            },
            tabBarActiveTintColor: colors.primary,
            tabBarInactiveTintColor: colors.textMuted,
            tabBarLabelStyle: { fontSize: 11, fontWeight: '600' },
          }}
        >
          <Tabs.Screen
            name="index"
            options={{
              title: 'Balance',
              headerTitle: 'GoPay',
              tabBarIcon: ({ color }) => <Text style={{ fontSize: 22, color }}>💳</Text>,
            }}
          />
          <Tabs.Screen
            name="history"
            options={{
              title: 'History',
              tabBarIcon: ({ color }) => <Text style={{ fontSize: 22, color }}>📋</Text>,
            }}
          />
          <Tabs.Screen
            name="agents"
            options={{
              title: 'Agents',
              tabBarIcon: ({ color }) => <Text style={{ fontSize: 22, color }}>📍</Text>,
            }}
          />
          <Tabs.Screen
            name="settings"
            options={{
              title: 'Settings',
              tabBarIcon: ({ color }) => <Text style={{ fontSize: 22, color }}>⚙️</Text>,
            }}
          />
        </Tabs>
      </AuthGate>
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  authContainer: {
    flex: 1,
    backgroundColor: colors.background,
    justifyContent: 'center',
    alignItems: 'center',
    padding: spacing.xl,
  },
  lockIcon: {
    fontSize: 64,
    marginBottom: spacing.lg,
  },
  authTitle: {
    fontSize: fontSize.xxl,
    fontWeight: '700',
    color: colors.text,
    marginBottom: spacing.xs,
  },
  authSubtitle: {
    fontSize: fontSize.md,
    color: colors.textSecondary,
    marginBottom: spacing.xl,
  },
  authText: {
    fontSize: fontSize.md,
    color: colors.textSecondary,
  },
  authBtn: {
    backgroundColor: colors.primary,
    paddingHorizontal: spacing.xxl,
    paddingVertical: spacing.md,
    borderRadius: radius.md,
  },
  authBtnText: {
    fontSize: fontSize.md,
    fontWeight: '700',
    color: '#fff',
  },
});
