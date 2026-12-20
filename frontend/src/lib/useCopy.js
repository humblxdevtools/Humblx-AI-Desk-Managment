import { useCallback, useEffect, useState } from 'react';
import { api } from './api.js';

// BCP-47 tags the caller side speaks to the server: the dictionary name maps to the tag the Sarvam models
// use (Saaras v4 transcription, sarvam-105b extraction, Bulbul v4 Flash voice). Names the voice model does
// not support simply send no tag, so the server keeps its configured default.
const LOCALE_TAGS = {
  English: 'en-IN',
  Hindi: 'hi-IN',
  Tamil: 'ta-IN',
  Malayalam: 'ml-IN',
  Bengali: 'bn-IN',
  Gujarati: 'gu-IN',
  Kannada: 'kn-IN',
  Marathi: 'mr-IN',
  Odia: 'od-IN',
  Punjabi: 'pa-IN',
  Telugu: 'te-IN',
  Assamese: 'as-IN',
  Urdu: 'ur-IN'
};

const TAG_NAMES = {
  'hi-IN': 'Hindi',
  'ta-IN': 'Tamil',
  'ml-IN': 'Malayalam',
  'hi-Latn': 'Hinglish',
  'en-IN': 'English'
};

// Latin-script Hinglish words: two distinct markers mean the message is code-mixed Hindi-English rather than
// plain English. This is a hint for the interface only; the request extraction and Saaras v4 detect the
// language themselves on the server.
const HINGLISH_MARKERS = [
  'mujhe', 'mujhko', 'chahiye', 'chaiye', 'chahie', 'paani', 'pani', 'botal', 'bhej', 'bhejo', 'bhejiye', 'karo',
  'kardo', 'nahi', 'haan', 'mein', 'jaldi', 'khatam', 'sabun', 'kapda', 'tanki', 'khali', 'tuta', 'toota', 'raha',
  'raha', 'kitna', 'kitne', 'kahan', 'kaise', 'aap', 'mera', 'meri', 'ek', 'do', 'teen', 'chaar', 'paanch', 'saat'
];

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
  const [detectedTag, setDetectedTag] = useState('');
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
    let tag = '';
    let name = '';
    if (devanagari) {
      tag = 'hi-IN';
      name = 'Hindi';
    } else if (tamil) {
      tag = 'ta-IN';
      name = 'Tamil';
    } else if (malayalam) {
      tag = 'ml-IN';
      name = 'Malayalam';
    } else if (!/[\u0080-\uFFFF]/.test(text)) {
      // Latin script only: two distinct Hinglish markers mean code-mixed Hindi-English, not plain English.
      const words = text.toLowerCase().split(/[^a-z]+/).filter(Boolean);
      const markers = new Set(words.filter((word) => HINGLISH_MARKERS.includes(word)));
      if (markers.size >= 2) {
        tag = 'hi-Latn';
        name = 'Hinglish';
      }
    }
    setDetected(name);
    setDetectedTag(tag);
    if (locale !== 'auto') return;
    // Automatic only switches the interface when a script is unmistakable; it never rewrites the words.
    if (tag === 'hi-IN' && locales.includes('Hindi')) setEntriesFor('Hindi');
    else if (tag === 'ta-IN' && locales.includes('Tamil')) setEntriesFor('Tamil');
    else if (tag === 'ml-IN' && locales.includes('Malayalam')) setEntriesFor('Malayalam');
    else if (tag === 'hi-Latn' || tag === 'en-IN') setEntries(null);
  }, [locale, locales]);

  // followLanguage records the language tag a server transcription detected (Saaras v4 language_code) and
  // switches the interface when the caller left the language on Automatic.
  const followLanguage = useCallback((code) => {
    const raw = String(code || '').trim();
    if (!raw) return;
    const lower = raw.toLowerCase();
    let tag = '';
    if (lower.startsWith('hi-latn') || lower === 'hinglish') tag = 'hi-Latn';
    else if (lower.startsWith('hi')) tag = 'hi-IN';
    else if (lower.startsWith('ta')) tag = 'ta-IN';
    else if (lower.startsWith('ml')) tag = 'ml-IN';
    else if (lower.startsWith('en')) tag = 'en-IN';
    else tag = raw;
    const name = TAG_NAMES[tag] || '';
    setDetected(name);
    setDetectedTag(tag);
    if (locale !== 'auto') return;
    if (tag === 'hi-IN' && locales.includes('Hindi')) setEntriesFor('Hindi');
    else if (tag === 'ta-IN' && locales.includes('Tamil')) setEntriesFor('Tamil');
    else if (tag === 'ml-IN' && locales.includes('Malayalam')) setEntriesFor('Malayalam');
    else if (tag === 'hi-Latn' || tag === 'en-IN') setEntries(null);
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

  // The language tag sent with a draft (language_hint) and with an assistant call turn (language_code): an
  // explicit locale choice wins; on Automatic the detected tag follows the text or transcription, and a
  // blank tag lets the server keep its configured default.
  const languageCode = locale === 'auto' ? detectedTag : LOCALE_TAGS[locale] || '';

  return {
    locale,
    locales,
    setLocale,
    t,
    questionCopy,
    followInput,
    followLanguage,
    languageCode,
    notice,
    detected,
    error,
    active: entries ? locale : 'en'
  };
}
