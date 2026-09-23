import React, { useCallback, useEffect, useState } from 'react';
import {
  View,
  FlatList,
  Text,
  StyleSheet,
  Pressable,
  ActivityIndicator,
  RefreshControl,
} from 'react-native';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { colors } from '@/theme/colors';
import { spacing, fontSize, radius } from '@/theme/spacing';
import { TransactionItem } from '@/components/TransactionItem';
import { EmptyState } from '@/components/EmptyState';
import { getTransactions } from '@/api/transactions';
import type { Transaction, NFCCardData, NFCTransaction } from '@/types';

type DataSource = 'card' | 'server';

const LAST_CARD_KEY = 'gopay_last_card';
const PAGE_SIZE = 20;

export default function HistoryScreen() {
  const [source, setSource] = useState<DataSource>('card');
  const [cardTxns, setCardTxns] = useState<NFCTransaction[]>([]);
  const [serverTxns, setServerTxns] = useState<Transaction[]>([]);
  const [cardUID, setCardUID] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [hasMore, setHasMore] = useState(true);
  const [offset, setOffset] = useState(0);

  // Load cached card data on mount
  useEffect(() => {
    AsyncStorage.getItem(LAST_CARD_KEY).then((stored) => {
      if (stored) {
        try {
          const data: NFCCardData = JSON.parse(stored);
          setCardUID(data.uid);
          setCardTxns(data.transactions || []);
        } catch {}
      }
    });
  }, []);

  // Fetch server transactions
  const fetchServerTxns = useCallback(
    async (reset = false) => {
      if (!cardUID) return;
      const newOffset = reset ? 0 : offset;
      setLoading(true);
      try {
        const res = await getTransactions({
          card_uid: cardUID,
          limit: PAGE_SIZE,
          offset: newOffset,
        });
        if (reset) {
          setServerTxns(res.transactions);
          setOffset(PAGE_SIZE);
        } else {
          setServerTxns((prev) => [...prev, ...res.transactions]);
          setOffset(newOffset + PAGE_SIZE);
        }
        setHasMore(res.transactions.length === PAGE_SIZE);
      } catch {
        // Offline — stay on card data
        if (source === 'server') setSource('card');
      } finally {
        setLoading(false);
        setRefreshing(false);
      }
    },
    [cardUID, offset, source],
  );

  // Auto-fetch when switching to server tab
  useEffect(() => {
    if (source === 'server' && serverTxns.length === 0 && cardUID) {
      fetchServerTxns(true);
    }
  }, [source, cardUID]);

  const handleRefresh = useCallback(() => {
    setRefreshing(true);
    if (source === 'server') {
      fetchServerTxns(true);
    } else {
      // Re-read cached card data
      AsyncStorage.getItem(LAST_CARD_KEY).then((stored) => {
        if (stored) {
          try {
            const data: NFCCardData = JSON.parse(stored);
            setCardTxns(data.transactions || []);
          } catch {}
        }
        setRefreshing(false);
      });
    }
  }, [source, fetchServerTxns]);

  const handleLoadMore = useCallback(() => {
    if (source === 'server' && hasMore && !loading) {
      fetchServerTxns();
    }
  }, [source, hasMore, loading, fetchServerTxns]);

  if (!cardUID) {
    return (
      <View style={styles.screen}>
        <EmptyState
          icon="💳"
          title="No Card Scanned"
          message="Go to Balance tab and tap your card to see transaction history."
        />
      </View>
    );
  }

  return (
    <View style={styles.screen}>
      {/* Source toggle */}
      <View style={styles.toggle}>
        <Pressable
          style={[styles.toggleBtn, source === 'card' && styles.toggleActive]}
          onPress={() => setSource('card')}
        >
          <Text style={[styles.toggleText, source === 'card' && styles.toggleTextActive]}>
            From Card ({cardTxns.length})
          </Text>
        </Pressable>
        <Pressable
          style={[styles.toggleBtn, source === 'server' && styles.toggleActive]}
          onPress={() => setSource('server')}
        >
          <Text style={[styles.toggleText, source === 'server' && styles.toggleTextActive]}>
            From Server
          </Text>
        </Pressable>
      </View>

      {source === 'card' ? (
        <FlatList
          data={cardTxns}
          keyExtractor={(item, i) => `card-${item.txnId}-${i}`}
          renderItem={({ item }) => <TransactionItem transaction={item} source="card" />}
          refreshControl={
            <RefreshControl
              refreshing={refreshing}
              onRefresh={handleRefresh}
              tintColor={colors.primary}
              colors={[colors.primary]}
            />
          }
          ListEmptyComponent={
            <EmptyState
              icon="📋"
              title="No Transactions"
              message="No transactions found on card. Make a purchase to see history."
            />
          }
          contentContainerStyle={styles.list}
        />
      ) : (
        <FlatList
          data={serverTxns}
          keyExtractor={(item) => String(item.id)}
          renderItem={({ item }) => <TransactionItem transaction={item} source="server" />}
          refreshControl={
            <RefreshControl
              refreshing={refreshing}
              onRefresh={handleRefresh}
              tintColor={colors.primary}
              colors={[colors.primary]}
            />
          }
          onEndReached={handleLoadMore}
          onEndReachedThreshold={0.3}
          ListFooterComponent={
            loading ? (
              <ActivityIndicator
                style={styles.loader}
                color={colors.primary}
                size="small"
              />
            ) : null
          }
          ListEmptyComponent={
            !loading ? (
              <EmptyState
                icon="🌐"
                title="No Server Data"
                message="Could not fetch transactions. Check your connection and try again."
              />
            ) : null
          }
          contentContainerStyle={styles.list}
        />
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  toggle: {
    flexDirection: 'row',
    margin: spacing.md,
    backgroundColor: colors.surface,
    borderRadius: radius.md,
    padding: 3,
  },
  toggleBtn: {
    flex: 1,
    paddingVertical: spacing.sm,
    borderRadius: radius.sm,
    alignItems: 'center',
  },
  toggleActive: {
    backgroundColor: colors.primary,
  },
  toggleText: {
    fontSize: fontSize.sm,
    fontWeight: '600',
    color: colors.textMuted,
  },
  toggleTextActive: {
    color: '#fff',
  },
  list: {
    flexGrow: 1,
  },
  loader: {
    padding: spacing.lg,
  },
});
