package org.planly.app;

/** Safe space in CSS pixels for the full-width editors and the split app header. */
final class DisplayInsets {
    final int top;
    final int headerTop;
    final int brandSpace;

    DisplayInsets(int topPx, int leftPx, int rightPx, boolean hasBounds, float density) {
        top = (int) Math.ceil(topPx / density);
        int left = (int) (leftPx / density);
        int right = (int) (rightPx / density);
        // Each side needs room for a 48dp target, a 16dp gutter and 8dp clearance.
        boolean besideCamera = top > 0 && hasBounds && left >= 72 && right >= 72;
        headerTop = besideCamera ? 0 : top;
        brandSpace = besideCamera ? left - 24 : 0;
    }
}
