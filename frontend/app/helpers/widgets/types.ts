import type { Component } from 'vue';
import type { I18nKey } from '~/composables/useI18n';

export interface WidgetData {
  title: string;
}

export interface WidgetDefinition {
  type: string;
  icon: string;
  nameKey: I18nKey;
  descriptionKey: I18nKey;
  component: Component;
  parseData: (raw: unknown) => WidgetData;
}

export interface TextChange {
  from: number;
  to: number;
  insert: string;
}

export type SourceEdit = (markdown: string) => TextChange | null;
