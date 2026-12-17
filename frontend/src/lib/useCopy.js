import { useCallback, useEffect, useState } from 'react';
import { api } from './api.js';

// Caller presentation language. The approved corpus keys copy by its English source text, so t() looks a
// string up verbatim and falls back to that English source when a key is missing. Canonical values (counts,
// room codes, references, service codes) are never translated, and switching language must not change the
// draft, the revision or the canonical facts.
export function useCopy() {
  const [locale, setLocaleState] = useState(() => sessionStorage.getItem('deskfirework.locale') || 'auto');
  const [locales, setLocales] = useState([]);
  const [entries, setEntries] = useState(null);
  const [notice, setNotice] = useState('');
  const [detected, setDetected] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    let cancelled = false;
    api
      .copyLocales()
      .then((result) => {
        if (!cancelled) {
          setLocales(result.locales || []);
          setNotice(result.notice || '');
        }
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (locale === 'auto' || locale === 'en') {
      setEntries(null);
      return;
    }
    let cancelled = false;
    api
      .copyDictionary(locale)
      .then((result) => {
        if (!cancelled) setEntries(result.entries || {});
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
    };
  }, [locale]);

  // Automatic follows what the caller typed or said when a clear script is recognised; without a detection
  // provider the honest outcome is English plus a note, never a guess.
  const followInput = useCallback((text) => {
    if (!text) return;
    const devanagari = /[\u0900-\u097F]/.test(text);
    const tamil = /[\u0B80-\u0BFF]/.test(text);
    const malayalam = /[\u0D00-\u0D7F]/.test(text);
    if (devanagari) setDetected('Hindi');
    else if (tamil) setDetected('Tamil');
    else if (malayalam) setDetected('Malayalam');
    else setDetected('');
    if (locale !== 'auto') return;
    // Automatic only switches when a script is unmistakable; it never rewrites the caller's words.
    if (devanagari && locales.includes('Hindi')) setEntriesFor('Hindi');
    else if (tamil && locales.includes('Tamil')) setEntriesFor('Tamil');
    else if (malayalam && locales.includes('Malayalam')) setEntriesFor('Malayalam');
  }, [locale, locales]);

  const setEntriesFor = useCallback((name) => {
    api
      .copyDictionary(name)
      .then((result) => setEntries(result.entries || {}))
      .catch(() => {});
  }, []);

  const setLocale = useCallback((next) => {
    setLocaleState(next);
    sessionStorage.setItem('deskfirework.locale', next);
    if (next === 'auto' || next === 'en') setEntries(null);
  }, []);

  const t = useCallback(
    (source, args) => {
      const template = entries?.[source] || source;
      if (!args) return template;
      // Positional {v0} placeholders and named {item} placeholders both resolve from the same argument bag,
      // so a generated question like "How many towel should we bring?" can use the approved template.
      return template.replace(/\{(\w+)\}/g, (match, name) => {
        const value = args[name] !== undefined ? args[name] : Number.isNaN(Number(name)) ? undefined : args[Number(name)];
        return value === undefined ? match : String(value);
      });
    },
    [entries]
  );

  // questionCopy picks the approved template for the server's question key, keeping canonical values intact.
  const questionCopy = useCallback(
    (question) => {
      if (!question) return '';
      if (question.copy_key === 'ask.quantity') {
        const item = question.item_name ? t(question.item_name) : 'item';
        return t('How many {item}?', { item });
      }
      if (question.copy_key === 'ask.room') return t('Which room or ward?');
      return t(question.fallback);
    },
    [t]
  );

  return { locale, locales, setLocale, t, questionCopy, notice, detected, error, active: entries ? locale : 'en' };
}
