# the 3rd target, this SHOULD work

.f main () () {
    ?let("blue", ?esc("34m"));
    ?let("reset", ?esc("0m"));

    ?pr("Hello, ");
    ?pr(?get("blue"));
    ?prl("ERODE.");
    ?pr(?get("reset"));
}

# works