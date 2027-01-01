# testing actual variable passing to erode functions

.f log (type, message) () {
    ?letc("reset",?esc("0m"));
    ?letc("color",?esc("36m"));
    .if (?eqcvl("type", "error")) {
        ?letc("color",?esc("31m"));
    }
    .if (?eqcvl("type", "info")) {
        ?letc("color",?esc("33m"));
    }
    .if (?eqcvl("type", "success")) {
        ?letc("color",?esc("32m"));
    }
    
    ?prl(?getc("color"), ?getc("type"), ":", ?getc("reset"), ?getc("message"));
}

.f main () () {
    ?log("error", "Failed to get pickle from jar :/");
    ?log("info", "Informative information informs informed informers about informees");
    ?log("success", "Successive succession leads to successive success");
}

# works
# but these are only simple benchmarks, don't build a whole OS in Erode. 
