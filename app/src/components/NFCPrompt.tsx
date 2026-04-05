import React, { useEffect, useRef } from 'react';
import { View, Text, StyleSheet, Animated, Easing, Pressable } from 'react-native';
import { colors } from '@/theme/colors';
import { spacing, radius, fontSize } from '@/theme/spacing';
import type { NFCState } from '@/hooks/useNFC';

interface NFCPromptProps {
  state: NFCState;
  onTap: () => void;
  onCancel: () => void;
  error?: string | null;
}

export function NFCPrompt({ state, onTap, onCancel, error }: NFCPromptProps) {
  const pulseAnim = useRef(new Animated.Value(1)).current;

  useEffect(() => {
    if (state === 'scanning') {
      const pulse = Animated.loop(
        Animated.sequence([
          Animated.timing(pulseAnim, {
            toValue: 1.15,
            duration: 800,
            easing: Easing.inOut(Easing.ease),
            useNativeDriver: true,
          }),
          Animated.timing(pulseAnim, {
            toValue: 1,
            duration: 800,
            easing: Easing.inOut(Easing.ease),
            useNativeDriver: true,
          }),
        ]),
      );
      pulse.start();
      return () => pulse.stop();
    } else {
      pulseAnim.setValue(1);
    }
  }, [state, pulseAnim]);

  if (state === 'scanning') {
    return (
      <View style={styles.container}>
        <Animated.View style={[styles.circle, { transform: [{ scale: pulseAnim }] }]}>
          <Text style={styles.nfcIcon}>📡</Text>
        </Animated.View>
        <Text style={styles.title}>Hold card near phone</Text>
        <Text style={styles.subtitle}>Keep card steady until read completes</Text>
        <Pressable onPress={onCancel} style={styles.cancelBtn}>
          <Text style={styles.cancelText}>Cancel</Text>
        </Pressable>
      </View>
    );
  }

  if (state === 'error') {
    return (
      <View style={styles.container}>
        <View style={[styles.circle, styles.errorCircle]}>
          <Text style={styles.nfcIcon}>✕</Text>
        </View>
        <Text style={styles.title}>Read Failed</Text>
        <Text style={styles.errorText}>{error || 'Could not read card'}</Text>
        <Pressable onPress={onTap} style={styles.retryBtn}>
          <Text style={styles.retryText}>Try Again</Text>
        </Pressable>
      </View>
    );
  }

  // idle state
  return (
    <View style={styles.container}>
      <Pressable onPress={onTap} style={styles.tapArea}>
        <View style={styles.circle}>
          <Text style={styles.nfcIcon}>💳</Text>
        </View>
        <Text style={styles.title}>Tap to Read Card</Text>
        <Text style={styles.subtitle}>Hold your GoPay card against the back of your phone</Text>
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    alignItems: 'center',
    justifyContent: 'center',
    paddingVertical: spacing.xxl,
  },
  tapArea: {
    alignItems: 'center',
  },
  circle: {
    width: 120,
    height: 120,
    borderRadius: 60,
    backgroundColor: colors.primary + '15',
    borderWidth: 2,
    borderColor: colors.primary + '40',
    justifyContent: 'center',
    alignItems: 'center',
    marginBottom: spacing.lg,
  },
  errorCircle: {
    backgroundColor: colors.error + '15',
    borderColor: colors.error + '40',
  },
  nfcIcon: {
    fontSize: 48,
  },
  title: {
    fontSize: fontSize.xl,
    fontWeight: '700',
    color: colors.text,
    marginBottom: spacing.xs,
  },
  subtitle: {
    fontSize: fontSize.sm,
    color: colors.textSecondary,
    textAlign: 'center',
    paddingHorizontal: spacing.xl,
  },
  errorText: {
    fontSize: fontSize.sm,
    color: colors.error,
    textAlign: 'center',
    paddingHorizontal: spacing.xl,
    marginBottom: spacing.md,
  },
  cancelBtn: {
    marginTop: spacing.lg,
    paddingHorizontal: spacing.xl,
    paddingVertical: spacing.sm,
    borderRadius: radius.md,
    borderWidth: 1,
    borderColor: colors.border,
  },
  cancelText: {
    fontSize: fontSize.md,
    color: colors.textSecondary,
  },
  retryBtn: {
    marginTop: spacing.sm,
    paddingHorizontal: spacing.xl,
    paddingVertical: spacing.sm,
    borderRadius: radius.md,
    backgroundColor: colors.primary,
  },
  retryText: {
    fontSize: fontSize.md,
    fontWeight: '600',
    color: '#fff',
  },
});
