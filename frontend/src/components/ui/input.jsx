import * as React from 'react';
import { Check, ChevronsUpDown, Search, X } from 'lucide-react';
import { cn } from '../../lib/utils.js';

// shadcn-style Input, Textarea, Label and Select on the measured control heights and radii.
const Input = React.forwardRef(function Input({ className, type = 'text', ...props }, ref) {
  return (
    <input
      type={type}
      ref={ref}
      className={cn(
        'flex h-9 w-full rounded-md border border-input bg-card px-3 py-1.5 text-body shadow-xs transition-[border-color,box-shadow]',
        'placeholder:text-muted-foreground file:border-0 file:bg-transparent file:text-body file:font-medium',
        'focus-visible:outline-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring',
        'disabled:cursor-not-allowed disabled:opacity-50 aria-[invalid=true]:border-destructive',
        className
      )}
      {...props}
    />
  );
});

const Textarea = React.forwardRef(function Textarea({ className, rows = 2, ...props }, ref) {
  return (
    <textarea
      rows={rows}
      ref={ref}
      className={cn(
        'flex w-full rounded-md border border-input bg-card px-3 py-2 text-body shadow-xs transition-[border-color,box-shadow]',
        'min-h-[64px] max-h-[160px] resize-y placeholder:text-muted-foreground',
        'focus-visible:outline-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring',
        'disabled:cursor-not-allowed disabled:opacity-50',
        className
      )}
      {...props}
    />
  );
});

// ---- searchable select (shadcn combobox: trigger + search input + option list) ---------------------------
// Select replaces the native <select> everywhere. Call sites keep the native shape (children <option> and an
// onChange receiving event.target.value), so every dropdown in the product gains the same search box, selected
// check, keyboard navigation (Up/Down/Home/End/Enter/Escape) and empty state without changing its data code.

function flattenText(node) {
  if (node === null || node === undefined || typeof node === 'boolean') return '';
  if (typeof node === 'string' || typeof node === 'number') return String(node);
  if (Array.isArray(node)) return node.map(flattenText).join('');
  if (React.isValidElement(node)) return flattenText(node.props.children);
  return '';
}

// collectOptions flattens <option> children, including arrays, fragments and mapped lists, into plain options.
function collectOptions(children, out = []) {
  React.Children.forEach(children, (child) => {
    if (child === null || child === undefined || typeof child === 'boolean') return;
    if (Array.isArray(child)) {
      collectOptions(child, out);
      return;
    }
    if (!React.isValidElement(child)) return;
    if (child.type === React.Fragment) {
      collectOptions(child.props.children, out);
      return;
    }
    if (child.type === 'option') {
      const label = flattenText(child.props.children).replace(/\s+/g, ' ').trim();
      const optionValue = child.props.value === undefined ? label : String(child.props.value);
      out.push({ value: optionValue, label, disabled: Boolean(child.props.disabled) });
      return;
    }
    if (child.props && child.props.children !== undefined) collectOptions(child.props.children, out);
  });
  return out;
}

// nextEnabled moves the highlight to the next option that is not disabled, wrapping at both ends.
function nextEnabled(options, current, step) {
  if (options.length === 0) return -1;
  let index = current + step;
  if (current < 0 && step < 0) index = options.length - 1;
  for (let attempts = 0; attempts < options.length; attempts += 1) {
    if (index < 0) index = options.length - 1;
    if (index >= options.length) index = 0;
    if (!options[index].disabled) return index;
    index += step;
  }
  return -1;
}

const Select = React.forwardRef(function Select(
  {
    className,
    triggerClassName,
    children,
    value,
    onChange,
    disabled = false,
    placeholder = '',
    searchPlaceholder = 'Search…',
    emptyMessage = 'No results found.',
    bare = false,
    hideIcon = false,
    align = 'start',
    'aria-label': ariaLabel,
    id
  },
  ref
) {
  const options = React.useMemo(() => collectOptions(children), [children]);
  const stringValue = value === undefined || value === null ? '' : String(value);
  const selected = options.find((option) => option.value === stringValue) || null;
  const listId = React.useId();
  const [open, setOpen] = React.useState(false);
  const [query, setQuery] = React.useState('');
  const [activeIndex, setActiveIndex] = React.useState(-1);
  const [panel, setPanel] = React.useState(null);
  const rootRef = React.useRef(null);
  const triggerRef = React.useRef(null);
  const searchRef = React.useRef(null);
  const listRef = React.useRef(null);

  const setTriggerRef = React.useCallback(
    (node) => {
      triggerRef.current = node;
      if (typeof ref === 'function') ref(node);
      else if (ref) ref.current = node;
    },
    [ref]
  );

  const normalizedQuery = query.trim().toLowerCase();
  const filtered = normalizedQuery
    ? options.filter(
        (option) => option.label.toLowerCase().includes(normalizedQuery) || option.value.toLowerCase().includes(normalizedQuery)
      )
    : options;

  const closeList = React.useCallback((focusTrigger = true) => {
    setOpen(false);
    if (focusTrigger) triggerRef.current?.focus();
  }, []);

  // The list is fixed-positioned from the trigger's rect so a modal or scroll container never clips it, and it
  // flips above the trigger when there is not enough room below.
  const positionPanel = React.useCallback(() => {
    const trigger = triggerRef.current;
    if (!trigger) return null;
    const rect = trigger.getBoundingClientRect();
    const spaceBelow = window.innerHeight - rect.bottom;
    const openUp = spaceBelow < 280 && rect.top > spaceBelow;
    const horizontal =
      align === 'end'
        ? { right: Math.max(8, window.innerWidth - rect.right) }
        : { left: Math.min(Math.max(8, rect.left), Math.max(8, window.innerWidth - 232)) };
    return {
      ...horizontal,
      ...(openUp ? { bottom: window.innerHeight - rect.top + 4 } : { top: rect.bottom + 4 }),
      minWidth: rect.width
    };
  }, [align]);

  const openList = React.useCallback(() => {
    if (disabled) return;
    setQuery('');
    const currentIndex = options.findIndex((option) => option.value === stringValue);
    const startIndex =
      currentIndex >= 0 && !options[currentIndex].disabled ? currentIndex : nextEnabled(options, currentIndex, 1);
    setActiveIndex(startIndex);
    setPanel(positionPanel());
    setOpen(true);
  }, [disabled, options, positionPanel, stringValue]);

  // Keep the list beside the trigger while the window resizes; a scroll outside the list closes it.
  React.useEffect(() => {
    if (!open) return undefined;
    const reposition = () => setPanel(positionPanel());
    const onScroll = (event) => {
      if (event.target instanceof Node && listRef.current?.contains(event.target)) return;
      setOpen(false);
    };
    window.addEventListener('resize', reposition);
    window.addEventListener('scroll', onScroll, true);
    return () => {
      window.removeEventListener('resize', reposition);
      window.removeEventListener('scroll', onScroll, true);
    };
  }, [open, positionPanel]);

  const commit = React.useCallback(
    (option) => {
      if (!option || option.disabled) return;
      onChange?.({ target: { value: option.value }, currentTarget: { value: option.value } });
      closeList();
    },
    [closeList, onChange]
  );

  // Focus the search box as soon as the list opens so typing filters immediately.
  React.useEffect(() => {
    if (!open) return undefined;
    const timer = window.setTimeout(() => searchRef.current?.focus(), 0);
    return () => window.clearTimeout(timer);
  }, [open]);

  // A click outside, or another field taking focus, closes the list without stealing focus.
  React.useEffect(() => {
    if (!open) return undefined;
    const onPointerDown = (event) => {
      if (!rootRef.current?.contains(event.target)) setOpen(false);
    };
    document.addEventListener('mousedown', onPointerDown, true);
    return () => document.removeEventListener('mousedown', onPointerDown, true);
  }, [open]);

  // A new search term restarts the highlight on the first matching option.
  React.useEffect(() => {
    if (open) setActiveIndex(nextEnabled(filtered, -1, 1));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [query]);

  // Keep the highlighted option inside the scrollable list.
  React.useEffect(() => {
    if (!open || activeIndex < 0) return;
    const node = listRef.current?.querySelector(`[data-index="${activeIndex}"]`);
    node?.scrollIntoView({ block: 'nearest' });
  }, [activeIndex, open]);

  const onTriggerKeyDown = (event) => {
    if (disabled) return;
    if (event.key === 'Enter' || event.key === ' ' || event.key === 'ArrowDown' || event.key === 'ArrowUp') {
      event.preventDefault();
      if (open) closeList(false);
      else openList();
    }
  };

  const onSearchKeyDown = (event) => {
    switch (event.key) {
      case 'Escape':
        event.preventDefault();
        closeList();
        break;
      case 'ArrowDown':
        event.preventDefault();
        setActiveIndex((current) => nextEnabled(filtered, current, 1));
        break;
      case 'ArrowUp':
        event.preventDefault();
        setActiveIndex((current) => nextEnabled(filtered, current, -1));
        break;
      case 'Home':
        event.preventDefault();
        setActiveIndex(nextEnabled(filtered, -1, 1));
        break;
      case 'End':
        event.preventDefault();
        setActiveIndex(nextEnabled(filtered, filtered.length, -1));
        break;
      case 'Enter': {
        event.preventDefault();
        const option = filtered[activeIndex];
        if (option && !option.disabled) commit(option);
        else if (filtered.length === 1) commit(filtered[0]);
        break;
      }
      case 'Tab':
        setOpen(false);
        break;
      default:
        break;
    }
  };

  return (
    <div ref={rootRef} className={cn('relative', bare ? '' : 'w-full', className)}>
      <button
        type="button"
        ref={setTriggerRef}
        id={id}
        role="combobox"
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        aria-controls={open ? listId : undefined}
        data-value={stringValue}
        disabled={disabled}
        onClick={() => (open ? closeList(false) : openList())}
        onKeyDown={onTriggerKeyDown}
        className={cn(
          'text-left focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-50',
          bare
            ? 'flex items-center'
            : 'flex h-9 w-full items-center justify-between gap-2 rounded-md border border-input bg-card px-3 py-1 text-body shadow-xs transition-[border-color,box-shadow] focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background',
          triggerClassName
        )}
      >
        <span className={cn('min-w-0 flex-1 truncate', selected ? 'text-foreground' : 'text-muted-foreground')}>
          {selected ? selected.label : placeholder || '\u00a0'}
        </span>
        {hideIcon ? null : <ChevronsUpDown size={15} className="shrink-0 text-muted-foreground" aria-hidden="true" />}
      </button>

      {open && panel ? (
        <div
          className="select-popover z-50 rounded-md border border-border bg-popover shadow-popover"
          style={{ position: 'fixed', ...panel }}
          onClick={(event) => event.stopPropagation()}
        >
          <div className="flex items-center gap-2 border-b border-border px-3">
            <Search size={14} className="shrink-0 text-muted-foreground" aria-hidden="true" />
            <input
              ref={searchRef}
              type="text"
              aria-label={`Search ${ariaLabel || 'options'}`}
              className="h-9 w-full min-w-0 border-0 bg-transparent p-0 text-body outline-none placeholder:text-muted-foreground"
              placeholder={searchPlaceholder}
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              onKeyDown={onSearchKeyDown}
            />
            {query ? (
              <button
                type="button"
                aria-label="Clear search"
                className="text-muted-foreground hover:text-foreground"
                onClick={() => {
                  setQuery('');
                  searchRef.current?.focus();
                }}
              >
                <X size={14} />
              </button>
            ) : null}
          </div>
          <ul
            ref={listRef}
            id={listId}
            role="listbox"
            aria-label={ariaLabel}
            className="max-h-[260px] list-none overflow-y-auto p-1"
          >
            {filtered.length === 0 ? (
              <li className="px-2 py-3 text-center text-caption text-muted-foreground">{emptyMessage}</li>
            ) : (
              filtered.map((option, index) => {
                const isSelected = option.value === stringValue;
                const isActive = index === activeIndex;
                return (
                  <li key={`${option.value}-${index}`} role="none">
                    <button
                      type="button"
                      role="option"
                      aria-selected={isSelected}
                      aria-disabled={option.disabled || undefined}
                      data-index={index}
                      disabled={option.disabled}
                      className={cn(
                        'flex w-full items-center justify-between gap-2 rounded-[4px] px-2 py-1.5 text-left text-body transition-colors',
                        isActive ? 'bg-accent text-accent-foreground' : 'hover:bg-accent hover:text-accent-foreground',
                        option.disabled ? 'pointer-events-none opacity-50' : ''
                      )}
                      onMouseEnter={() => setActiveIndex(index)}
                      onClick={() => commit(option)}
                    >
                      <span className="truncate">{option.label}</span>
                      {isSelected ? <Check size={15} className="shrink-0" aria-hidden="true" /> : null}
                    </button>
                  </li>
                );
              })
            )}
          </ul>
        </div>
      ) : null}
    </div>
  );
});

const Label = React.forwardRef(function Label({ className, children, ...props }, ref) {
  return (
    <label ref={ref} className={cn('flex flex-col gap-1 text-caption text-[--text-caption]', className)} {...props}>
      {children}
    </label>
  );
});

// SearchSelect is an explicit alias for the searchable Select combobox.
const SearchSelect = Select;

export { Input, Textarea, Select, SearchSelect, Label };
