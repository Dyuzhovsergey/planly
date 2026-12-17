package org.planly.app;

import static org.junit.Assert.assertEquals;
import org.junit.Test;

public class DisplayInsetsTest {
    @Test
    public void centeredCameraLeavesHeaderAtTheTopAndEditorsBelowTheLens() {
        DisplayInsets safe = new DisplayInsets(153, 420, 420, true, 2.5f);
        assertEquals(0, safe.headerTop);
        assertEquals(62, safe.top);
        assertEquals(144, safe.brandSpace);
    }

    @Test
    public void protectsBothControlsWhenCutoutIsOffCenterOrUnknown() {
        assertEquals(40, new DisplayInsets(80, 110, 510, true, 2).headerTop);
        assertEquals(40, new DisplayInsets(80, 510, 110, true, 2).headerTop);
        assertEquals(40, new DisplayInsets(80, 640, 640, false, 2).headerTop);
    }

    @Test
    public void noTopCutoutRestoresNormalLayoutAfterRotation() {
        DisplayInsets safe = new DisplayInsets(0, 0, 0, false, 3);
        assertEquals(0, safe.top);
        assertEquals(0, safe.headerTop);
        assertEquals(0, safe.brandSpace);
    }
}
