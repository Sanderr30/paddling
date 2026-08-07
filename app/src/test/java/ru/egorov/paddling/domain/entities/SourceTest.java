package ru.egorov.paddling.domain.entities;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;
import ru.egorov.paddling.domain.exceptions.EmptyValueException;
import ru.egorov.paddling.domain.model.Slug;
import ru.egorov.paddling.domain.model.Url;

class SourceTest {

    private Source makeSource(String name) {
        return Source.create(name, new Slug("rafting-ru"), new Url("https://rafting.ru"));
    }

    @Test
    void createdActiveByDefault() {
        assertTrue(makeSource("Rafting.ru").isActive());
    }

    @Test
    void activateDeactivate() {
        var source = makeSource("Rafting.ru");
        source.deactivate();
        assertFalse(source.isActive());
        source.activate();
        assertTrue(source.isActive());
    }

    @Test
    void rejectsEmptyName() {
        assertThrows(EmptyValueException.class, () -> makeSource("   "));
    }
}
