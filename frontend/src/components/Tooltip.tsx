import React, { createContext, useCallback, useContext, useState } from 'react';

export interface TooltipPayload {
  title: string;
  subtitle?: string;
  iconUrl?: string;
  html?: string;
  text?: string;
}

interface TooltipContextValue {
  show: (payload: TooltipPayload, e: React.MouseEvent) => void;
  move: (e: React.MouseEvent) => void;
  hide: () => void;
}

const TooltipContext = createContext<TooltipContextValue>({
  show: () => {},
  move: () => {},
  hide: () => {},
});

export function useTooltip() {
  return useContext(TooltipContext);
}

function sanitizeRiotHtml(raw: string): string {
  if (!raw) return '';
  let s = raw
    .replace(/<script[\s\S]*?<\/script>/gi, '')
    .replace(/on\w+="[^"]*"/gi, '')
    .replace(/<mainText>/gi, '')
    .replace(/<\/mainText>/gi, '')
    .replace(/<stats>/gi, '<div class="tt-stat">')
    .replace(/<\/stats>/gi, '</div>')
    .replace(/<attention>/gi, '<span class="tt-gold">')
    .replace(/<\/attention>/gi, '</span>')
    .replace(/<passive>/gi, '<span class="tt-passive">')
    .replace(/<\/passive>/gi, '</span>')
    .replace(/<active>/gi, '<span class="tt-passive">')
    .replace(/<\/active>/gi, '</span>')
    .replace(/<keywordMajor>/gi, '<span class="tt-gold">')
    .replace(/<\/keywordMajor>/gi, '</span>')
    .replace(/<magicDamage>/gi, '<span class="tt-magic">')
    .replace(/<\/magicDamage>/gi, '</span>')
    .replace(/<physicalDamage>/gi, '<span class="tt-physical">')
    .replace(/<\/physicalDamage>/gi, '</span>')
    .replace(/<healing>/gi, '<span class="tt-heal">')
    .replace(/<\/healing>/gi, '</span>')
    .replace(/<scaleAP>/gi, '<span class="tt-magic">')
    .replace(/<\/scaleAP>/gi, '</span>')
    .replace(/<scaleAD>/gi, '<span class="tt-physical">')
    .replace(/<\/scaleAD>/gi, '</span>')
    .replace(/<lol-uikit-tooltipped-keyword[^>]*>/gi, '<span class="tt-gold">')
    .replace(/<\/lol-uikit-tooltipped-keyword>/gi, '</span>')
    .replace(/<rules>/gi, '<div style="margin-top:6px;opacity:0.75;font-size:11px">')
    .replace(/<\/rules>/gi, '</div>')
    .replace(/<flavorText>/gi, '<div style="margin-top:6px;font-style:italic;opacity:0.7">')
    .replace(/<\/flavorText>/gi, '</div>')
    .replace(/<li>/gi, '<br/>• ')
    .replace(/<\/li>/gi, '');

  // Strip any unknown custom Riot XML tags while preserving safe HTML tags
  s = s.replace(/<\/?(?!(?:br|div|span|b|i|strong|em)\b)[a-zA-Z0-9_-]+[^>]*>/g, '');
  return s;
}

export const TooltipProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [payload, setPayload] = useState<TooltipPayload | null>(null);
  const [pos, setPos] = useState({ x: 0, y: 0 });

  const updatePosition = useCallback((e: React.MouseEvent) => {
    const rootEl = document.getElementById('root') as
      | (HTMLElement & { currentCSSZoom?: number })
      | null;
    const cssZoom =
      (rootEl && typeof rootEl.currentCSSZoom === 'number' && rootEl.currentCSSZoom > 0
        ? rootEl.currentCSSZoom
        : parseFloat(document.documentElement.style.getPropertyValue('--ui-zoom'))) || 1;

    const clientX = e.clientX / cssZoom;
    const clientY = e.clientY / cssZoom;
    const viewW = window.innerWidth / cssZoom;
    const viewH = window.innerHeight / cssZoom;

    const pad = 16;
    const estWidth = 325;
    const estHeight = 200;
    let x = clientX + 16;
    let y = clientY + 14;
    if (x + estWidth > viewW - pad) {
      x = Math.max(pad, clientX - estWidth - 12);
    }
    if (y + estHeight > viewH - pad) {
      y = Math.max(pad, clientY - estHeight - 10);
    }
    setPos({ x, y });
  }, []);

  const show = useCallback(
    (next: TooltipPayload, e: React.MouseEvent) => {
      setPayload(next);
      updatePosition(e);
    },
    [updatePosition],
  );

  const hide = useCallback(() => setPayload(null), []);

  return (
    <TooltipContext.Provider value={{ show, move: updatePosition, hide }}>
      {children}
      {payload && (
        <div className="rb-tooltip" style={{ left: pos.x, top: pos.y }}>
          <div className="rb-tooltip-head">
            {payload.iconUrl && (
              <img src={payload.iconUrl} alt="" className="rb-tooltip-icon" />
            )}
            <div style={{ minWidth: 0 }}>
              <div className="rb-tooltip-title">{payload.title}</div>
              {payload.subtitle && <div className="rb-tooltip-sub">{payload.subtitle}</div>}
            </div>
          </div>
          {payload.html ? (
            <div
              className="rb-tooltip-body"
              dangerouslySetInnerHTML={{ __html: sanitizeRiotHtml(payload.html) }}
            />
          ) : payload.text ? (
            <div className="rb-tooltip-body">{payload.text}</div>
          ) : null}
        </div>
      )}
    </TooltipContext.Provider>
  );
};
