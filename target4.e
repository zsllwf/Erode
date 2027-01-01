# testing other function definitions

.f greet () () {
    ?prl("Hello!");
}

.f main () () {
    ?greet();
}

# works