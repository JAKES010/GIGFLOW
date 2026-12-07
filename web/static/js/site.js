(function () {
            var menuButton = document.querySelector(".menu-toggle");
            var navigation = document.getElementById("primary-navigation");

            function openTargetDetails() {
                var target = location.hash ? document.getElementById(location.hash.slice(1)) : null;
                if (target && target.tagName === "DETAILS") {
                    target.open = true;
                }
            }

            openTargetDetails();
            window.addEventListener("hashchange", openTargetDetails);

            if (!menuButton || !navigation) {
                return;
            }

            function closeMenu() {
                menuButton.setAttribute("aria-expanded", "false");
                menuButton.setAttribute("aria-label", "Open navigation menu");
                navigation.classList.remove("is-open");
            }

            menuButton.addEventListener("click", function () {
                var isExpanded = menuButton.getAttribute("aria-expanded") === "true";
                menuButton.setAttribute("aria-expanded", String(!isExpanded));
                menuButton.setAttribute("aria-label", isExpanded ? "Open navigation menu" : "Close navigation menu");
                navigation.classList.toggle("is-open", !isExpanded);
            });

            navigation.addEventListener("click", function (event) {
                if (event.target.closest("a")) {
                    closeMenu();
                }
            });

            document.addEventListener("click", function (event) {
                if (
                    menuButton.getAttribute("aria-expanded") === "true" &&
                    !navigation.contains(event.target) &&
                    !menuButton.contains(event.target)
                ) {
                    closeMenu();
                }
            });

            document.addEventListener("keydown", function (event) {
                if (event.key === "Escape" && menuButton.getAttribute("aria-expanded") === "true") {
                    closeMenu();
                    menuButton.focus();
                }
            });
        }());
