import React, { useState, useEffect, useCallback } from 'react';
import {
  View,
  Text,
  StyleSheet,
  Switch,
  TextInput,
  Pressable,
  ScrollView,
  Alert,
  KeyboardAvoidingView,
  Platform,
} from 'react-native';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { colors } from '@/theme/colors';
import { spacing, fontSize, radius } from '@/theme/spacing';
import { useAuth } from '@/hooks/useAuth';
import { getServerUrl, setServerUrl } from '@/api/client';

const LAST_CARD_KEY = 'gopay_last_card';

export default function SettingsScreen() {
  const { authEnabled, biometricAvailable, toggleAuth } = useAuth();
  const [serverUrl, setServerUrlState] = useState('');
  const [editingUrl, setEditingUrl] = useState(false);
  const [urlInput, setUrlInput] = useState('');
  const [lastCardUID, setLastCardUID] = useState<string | null>(null);

  useEffect(() => {
    getServerUrl().then(setServerUrlState);
    AsyncStorage.getItem(LAST_CARD_KEY).then((stored) => {
      if (stored) {
        try {
          const data = JSON.parse(stored);
          setLastCardUID(data.uid || null);
        } catch {}
      }
    });
  }, []);

  const handleToggleAuth = useCallback(
    async (value: boolean) => {
      const success = await toggleAuth(value);
      if (!success) {
        Alert.alert('Failed', 'Could not verify biometric authentication.');
      }
    },
    [toggleAuth],
  );

  const handleSaveUrl = useCallback(async () => {
    const trimmed = urlInput.trim();
    if (!trimmed) return;
    // Basic URL validation
    if (!trimmed.startsWith('http://') && !trimmed.startsWith('https://')) {
      Alert.alert('Invalid URL', 'Server URL must start with http:// or https://');
      return;
    }
    await setServerUrl(trimmed);
    setServerUrlState(trimmed);
    setEditingUrl(false);
  }, [urlInput]);

  const handleClearCard = useCallback(async () => {
    Alert.alert('Clear Card Data', 'Remove cached card data from this device?', [
      { text: 'Cancel', style: 'cancel' },
      {
        text: 'Clear',
        style: 'destructive',
        onPress: async () => {
          await AsyncStorage.removeItem(LAST_CARD_KEY);
          setLastCardUID(null);
        },
      },
    ]);
  }, []);

  return (
    <KeyboardAvoidingView
      style={styles.screen}
      behavior={Platform.OS === 'ios' ? 'padding' : undefined}
    >
      <ScrollView contentContainerStyle={styles.content}>
        {/* Security section */}
        <Text style={styles.sectionHeader}>Security</Text>
        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowInfo}>
              <Text style={styles.rowTitle}>Biometric Lock</Text>
              <Text style={styles.rowSubtitle}>
                {biometricAvailable
                  ? 'Require fingerprint or face to open app'
                  : 'Not available on this device'}
              </Text>
            </View>
            <Switch
              value={authEnabled}
              onValueChange={handleToggleAuth}
              disabled={!biometricAvailable}
              trackColor={{ false: colors.border, true: colors.primary + '60' }}
              thumbColor={authEnabled ? colors.primary : colors.textMuted}
            />
          </View>
        </View>

        {/* Server section */}
        <Text style={styles.sectionHeader}>Connection</Text>
        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowInfo}>
              <Text style={styles.rowTitle}>Server URL</Text>
              <Text style={styles.rowSubtitle} numberOfLines={1}>
                {serverUrl}
              </Text>
            </View>
            <Pressable
              onPress={() => {
                setUrlInput(serverUrl);
                setEditingUrl(!editingUrl);
              }}
              style={styles.editBtn}
            >
              <Text style={styles.editBtnText}>{editingUrl ? 'Cancel' : 'Edit'}</Text>
            </Pressable>
          </View>

          {editingUrl && (
            <View style={styles.urlEdit}>
              <TextInput
                style={styles.urlInput}
                value={urlInput}
                onChangeText={setUrlInput}
                placeholder="http://192.168.1.100:8080"
                placeholderTextColor={colors.textMuted}
                autoCapitalize="none"
                autoCorrect={false}
                keyboardType="url"
              />
              <Pressable onPress={handleSaveUrl} style={styles.saveBtn}>
                <Text style={styles.saveBtnText}>Save</Text>
              </Pressable>
            </View>
          )}
        </View>

        {/* Data section */}
        <Text style={styles.sectionHeader}>Data</Text>
        <View style={styles.card}>
          <View style={styles.row}>
            <View style={styles.rowInfo}>
              <Text style={styles.rowTitle}>Cached Card</Text>
              <Text style={styles.rowSubtitle}>
                {lastCardUID
                  ? `Card UID: ••••${lastCardUID.slice(-4).toUpperCase()}`
                  : 'No card data cached'}
              </Text>
            </View>
            {lastCardUID && (
              <Pressable onPress={handleClearCard} style={styles.clearBtn}>
                <Text style={styles.clearBtnText}>Clear</Text>
              </Pressable>
            )}
          </View>
        </View>

        {/* About section */}
        <Text style={styles.sectionHeader}>About</Text>
        <View style={styles.card}>
          <View style={styles.infoRow}>
            <Text style={styles.infoLabel}>App</Text>
            <Text style={styles.infoValue}>GoPay Companion</Text>
          </View>
          <View style={styles.infoRow}>
            <Text style={styles.infoLabel}>Version</Text>
            <Text style={styles.infoValue}>1.0.0</Text>
          </View>
          <View style={[styles.infoRow, { borderBottomWidth: 0 }]}>
            <Text style={styles.infoLabel}>Platform</Text>
            <Text style={styles.infoValue}>Android (NFC)</Text>
          </View>
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  content: {
    padding: spacing.md,
    paddingBottom: spacing.xxl * 2,
  },
  sectionHeader: {
    fontSize: fontSize.xs,
    fontWeight: '700',
    color: colors.textMuted,
    textTransform: 'uppercase',
    letterSpacing: 1,
    marginTop: spacing.lg,
    marginBottom: spacing.sm,
    marginLeft: spacing.xs,
  },
  card: {
    backgroundColor: colors.surface,
    borderRadius: radius.lg,
    overflow: 'hidden',
  },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    padding: spacing.md,
  },
  rowInfo: {
    flex: 1,
    marginRight: spacing.md,
  },
  rowTitle: {
    fontSize: fontSize.md,
    fontWeight: '600',
    color: colors.text,
  },
  rowSubtitle: {
    fontSize: fontSize.xs,
    color: colors.textSecondary,
    marginTop: 2,
  },
  editBtn: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: radius.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  editBtnText: {
    fontSize: fontSize.sm,
    color: colors.primary,
    fontWeight: '600',
  },
  urlEdit: {
    flexDirection: 'row',
    paddingHorizontal: spacing.md,
    paddingBottom: spacing.md,
    gap: spacing.sm,
  },
  urlInput: {
    flex: 1,
    backgroundColor: colors.background,
    borderRadius: radius.sm,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    color: colors.text,
    fontSize: fontSize.sm,
    borderWidth: 1,
    borderColor: colors.border,
  },
  saveBtn: {
    backgroundColor: colors.primary,
    paddingHorizontal: spacing.md,
    borderRadius: radius.sm,
    justifyContent: 'center',
  },
  saveBtnText: {
    fontSize: fontSize.sm,
    fontWeight: '700',
    color: '#fff',
  },
  clearBtn: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.xs,
    borderRadius: radius.sm,
    backgroundColor: colors.error + '15',
  },
  clearBtnText: {
    fontSize: fontSize.sm,
    color: colors.error,
    fontWeight: '600',
  },
  infoRow: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    padding: spacing.md,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
  },
  infoLabel: {
    fontSize: fontSize.sm,
    color: colors.textSecondary,
  },
  infoValue: {
    fontSize: fontSize.sm,
    color: colors.text,
    fontWeight: '600',
  },
});
