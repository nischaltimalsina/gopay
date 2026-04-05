import React from 'react';
import { View, Text, StyleSheet } from 'react-native';
import { colors } from '@/theme/colors';
import { spacing, radius, fontSize } from '@/theme/spacing';
import { formatNPR, timeAgo, txnTypeLabel } from '@/utils/format';
import type { NFCTransaction, Transaction } from '@/types';

interface NFCTransactionItemProps {
  transaction: NFCTransaction;
  source: 'card';
}

interface ServerTransactionItemProps {
  transaction: Transaction;
  source: 'server';
}

type TransactionItemProps = NFCTransactionItemProps | ServerTransactionItemProps;

export function TransactionItem(props: TransactionItemProps) {
  const isCard = props.source === 'card';
  const txn = props.transaction;

  let amount: number;
  let typeLabel: string;
  let timestamp: number | string;
  let isCredit: boolean;

  if (isCard) {
    const nfcTxn = txn as NFCTransaction;
    amount = nfcTxn.amount;
    typeLabel = txnTypeLabel(nfcTxn.txnType);
    timestamp = nfcTxn.timestamp;
    isCredit = nfcTxn.amount > 0;
  } else {
    const serverTxn = txn as Transaction;
    amount = serverTxn.type === 'debit' ? -serverTxn.amount : serverTxn.amount;
    typeLabel = txnTypeLabel(serverTxn.type);
    timestamp = serverTxn.created_at;
    isCredit = serverTxn.type !== 'debit';
  }

  const amountColor = isCredit ? colors.success : colors.error;
  const amountPrefix = isCredit ? '+' : '';

  return (
    <View style={styles.container}>
      <View style={[styles.icon, { backgroundColor: isCredit ? colors.success + '20' : colors.error + '20' }]}>
        <Text style={[styles.iconText, { color: amountColor }]}>
          {isCredit ? '↓' : '↑'}
        </Text>
      </View>
      <View style={styles.details}>
        <Text style={styles.type}>{typeLabel}</Text>
        <Text style={styles.time}>{timeAgo(timestamp)}</Text>
      </View>
      <Text style={[styles.amount, { color: amountColor }]}>
        {amountPrefix}{formatNPR(Math.abs(amount))}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flexDirection: 'row',
    alignItems: 'center',
    paddingVertical: spacing.md,
    paddingHorizontal: spacing.md,
    borderBottomWidth: StyleSheet.hairlineWidth,
    borderBottomColor: colors.border,
  },
  icon: {
    width: 40,
    height: 40,
    borderRadius: radius.full,
    justifyContent: 'center',
    alignItems: 'center',
    marginRight: spacing.md,
  },
  iconText: {
    fontSize: fontSize.lg,
    fontWeight: '700',
  },
  details: {
    flex: 1,
  },
  type: {
    fontSize: fontSize.md,
    fontWeight: '600',
    color: colors.text,
  },
  time: {
    fontSize: fontSize.xs,
    color: colors.textMuted,
    marginTop: 2,
  },
  amount: {
    fontSize: fontSize.md,
    fontWeight: '700',
  },
});
