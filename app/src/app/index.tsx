import React, { useCallback, useEffect, useState } from 'react';
import { View, ScrollView, Text, StyleSheet, RefreshControl, Platform } from 'react-native';
import { colors } from '@/theme/colors';
import { spacing, fontSize, radius } from '@/theme/spacing';
import { useNFC } from '@/hooks/useNFC';
import { CardDisplay } from '@/components/CardDisplay';
import { TransactionItem } from '@/components/TransactionItem';
import { NFCPrompt } from '@/components/NFCPrompt';
import { EmptyState } from '@/components/EmptyState';
import { getCard } from '@/api/cards';
import { formatNPR } from '@/utils/format';
import type { Card } from '@/types';

export default function BalanceScreen() {
  const { nfcAvailable, state, cardData, error, readCard, cancelScan } = useNFC();
  const [serverCard, setServerCard] = useState<Card | null>(null);
  const [syncing, setSyncing] = useState(false);

  // Fetch server data when we have a card UID
  const syncWithServer = useCallback(async (uid: string) => {
    setSyncing(true);
    try {
      const card = await getCard(uid);
      setServerCard(card);
    } catch {
      // Offline — no problem, we have card data
    } finally {
      setSyncing(false);
    }
  }, []);

  useEffect(() => {
    if (cardData?.uid) {
      syncWithServer(cardData.uid);
    }
  }, [cardData?.uid, syncWithServer]);

  const handleRefresh = useCallback(async () => {
    if (cardData?.uid) {
      await syncWithServer(cardData.uid);
    }
  }, [cardData?.uid, syncWithServer]);

  if (Platform.OS !== 'android') {
    return (
      <View style={styles.screen}>
        <EmptyState
          icon="📱"
          title="Android Only"
          message="NFC card reading is only available on Android devices."
        />
      </View>
    );
  }

  if (!nfcAvailable && !cardData) {
    return (
      <View style={styles.screen}>
        <EmptyState
          icon="📡"
          title="NFC Not Available"
          message="Your device does not support NFC or NFC is disabled. Enable NFC in device settings."
        />
      </View>
    );
  }

  return (
    <ScrollView
      style={styles.screen}
      contentContainerStyle={styles.content}
      refreshControl={
        <RefreshControl
          refreshing={syncing}
          onRefresh={handleRefresh}
          tintColor={colors.primary}
          colors={[colors.primary]}
        />
      }
    >
      {cardData ? (
        <>
          <CardDisplay card={cardData} />

          {/* Server sync indicator */}
          {serverCard && (
            <View style={styles.syncBadge}>
              <Text style={styles.syncDot}>●</Text>
              <Text style={styles.syncText}>
                Server balance: {formatNPR(serverCard.balance_snapshot)}
              </Text>
            </View>
          )}

          {/* Recent card transactions */}
          {cardData.transactions.length > 0 && (
            <View style={styles.section}>
              <Text style={styles.sectionTitle}>Recent (from card)</Text>
              {cardData.transactions.slice(0, 5).map((txn, i) => (
                <TransactionItem key={txn.txnId || i} transaction={txn} source="card" />
              ))}
            </View>
          )}

          {/* Tap again prompt */}
          <View style={styles.tapAgain}>
            <NFCPrompt state={state} onTap={readCard} onCancel={cancelScan} error={error} />
          </View>
        </>
      ) : (
        <NFCPrompt state={state} onTap={readCard} onCancel={cancelScan} error={error} />
      )}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  content: {
    paddingTop: spacing.md,
    paddingBottom: spacing.xxl * 2,
  },
  syncBadge: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    marginTop: spacing.xs,
    gap: spacing.xs,
  },
  syncDot: {
    fontSize: 8,
    color: colors.success,
  },
  syncText: {
    fontSize: fontSize.xs,
    color: colors.textMuted,
  },
  section: {
    marginTop: spacing.lg,
    backgroundColor: colors.surface,
    marginHorizontal: spacing.md,
    borderRadius: radius.lg,
    overflow: 'hidden',
  },
  sectionTitle: {
    fontSize: fontSize.sm,
    fontWeight: '700',
    color: colors.textSecondary,
    textTransform: 'uppercase',
    letterSpacing: 0.5,
    paddingHorizontal: spacing.md,
    paddingTop: spacing.md,
    paddingBottom: spacing.sm,
  },
  tapAgain: {
    marginTop: spacing.lg,
    opacity: 0.7,
    transform: [{ scale: 0.85 }],
  },
});
