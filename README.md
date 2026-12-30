<p align="center">
  <img src="logo/runview.png" width="37.5%" />
</p>

**RunView.py** is a viewing and analysis tool for Python code. It displays variable states and function call results in a comprehensive and convenient way, enabling a better understanding of the code under investigation.

RunView.py can be useful in several scenarios:
- Replacing step-by-step debugging using conventional tools with a convenient "bird's eye" view of everything that happened in the course of the run.
- Quality control of AI-generated code and unit tests by looking at the overall diversity of values retrieved from a given variable of function.
- A visualization tool for code reviews.
- A Python learning tool for beginners.

## License

RunView.py is available under a multi-license model:

- **Non-commercial use** (personal, academic, research, non-profit): Free under the [PolyForm Noncommercial License 1.0.0](LICENSE).
- **Commercial evaluation**: Free for up to 30 days under the [PolyForm Free Trial License 1.0.0](LICENSE-TRIAL.md).
- **Commercial use after 30 days**: Requires a paid license key. See [LICENSE-COMMERCIAL.md](LICENSE-COMMERCIAL.md).

Commercial licenses can be purchased for $100 per user at:

https://buy.polar.sh/polar_cl_BwFJ0igYTo7iFq14YdgMHydP0xp2zJXnScFRK4BUj9K

After purchasing a license, use the ```--key``` option to register the license key.

## Requirements

RunView.py works on Python 3.0 or later.

## Setup

To install RunView.py from PyPI:

```$ pip install runview```

Hint: You may need to add runview to your system path or add executable permission. Do find out the exact install location, use:

```$ pip show -f runview```

To install RunView.py manually, extract the archive in the [releases page](https://github.com/mayugasoftware/runviewpy/releases) that matches your OS and architecture, or use the [install script](./install.sh):

```
$ curl -fsSLO https://raw.githubusercontent.com/mayugasoftware/runviewpy/main/install.sh
$ less install.sh
$ bash install.sh
```

## Introduction

RunView.py works by injecting code into the project being analyzed (instrumentation). The injected code records occurrences of events in the code such as object references, function calls and assignments. It then creates a single, standalone HTML file that shows a navigable view of the project, with occurrences of every code event grouped in a table:

<img src="screenshots/event_table.png" width="67%" />

The user can browse through the code and assess its integrity and the diversity of the values it produces. The user can also see, in a separate view, all the event occurrences downstream of a function call, i.e, everything that happened from the call to the return from the function:

![](screenshots/downstream.png)

## Usage

[Usage examples](examples)

The snippets below assume ```runview``` is in the system path after installing. If it is not, add it manually or replace ```runview``` with the full path.

RunView.py is launched by calling it with a pointer to the root directory of the project, along with the python command line (with or without including the python executable):

```$ runview --project-root /my/project/dir /usr/bin/python3 -m pytest tests/my_test.py```

or:

```$ runview --project-root /my/project/dir -m pytest tests/my_test.py```

If a python executable is not included, RunView.py will search for the best match. 

Alternatively, it can be called with a script file, which can run several python commands:

```
$ cat my_script.sh
python3 workflows/run_workflow_1.py
python3 workflows/run_workflow_2.py
python3 workflows/run_workflow_3.py
```

```$ runview --project-root /my/project/dir --script-file ~/scripts/my_script.sh```

Note that any directory or file path in the Python call or inside the actual code should be relative to the project root, since RunView.py creates a temporary copy of the project in a different location.

### Optional arguments

#### Preliminary run to check project suitability
RunView.py Requires that the Python command(s) can be run from the top directory in a temporary copy of the project being analyzed. This means that all directory and file references must be accessible from the new location: absolute paths should point to a volume available from the system's temp directory, and relative paths should only point to entities inside the project. To check if a project meets those requirement, use --dry-run to test the temporary copy without instrumenting the code.  

#### Controlling which parts of the code get analyzed
--include-code and --exclude-code can fine-tune which directories and/or files to include in the analysis. Both are comma-separated lists of prefixes. --include-code will lead to analyzing only files or directories whose name begins with one of the provided prefixes, and --exclude code will do the opposite: include everything but files or directories beginning with the provided prefixes.

```
$ runview --project-root /projects/math/ --include-code src/trig.py,test/test_trig.py -m test.test_trig

$ runview --project-root /projects/request_processor --exclude-code high_load -m pytest
```

Note that paths to include or exclude must be relative to the projct root, and that --include-code and --exclude code cannot be used together (mutually exclusive).

#### Controlling what gets recorded
The user may want to tweak what kind of events and how many event occurrences are recorded in order to reduce run time, resource usage or visual clutter.

--detailed: Record all event types. By default, only object reference ("get") and function call ("call") events are recorded. Other events, such as assignments, loops, function and class definitions, are ignored. Including the --detailed argument will cause all events to be recorded.

--max-occurrences: The maximum number of occurrences to record for each event. By default, 1000 occurrences are recorded per event. Set to 0 for an unlimited number of occurrences (use caution!)

--data-types: Additional data types for which to record values. By default, values are recorded for Python primitives: int, float, bool, string, whether as scalars or as elements in tuples, lists, sets or dicts. For other types, the event is recorded without the value. --data-types is a comma-separated list of additional data types to record values for (using their ```__str__``` method). The types should be specified using their internal name, obtained by ```type(var).___name___```:

```$ runview --project-root /machine_learning/nn --datatypes Tensor -m unittest```

<img src="screenshots/data_types.png" width="67%" />

#### Adjusting appearance
--float-precision: Precision for rounding recorded float values, 0 for no rounding (default 6)

--str-max-char: Maximum number of characters to keep in recorded values, 0 for no limit (default 100).

#### File outputs
--output-file: The filename for the HTML output (default: runview.html).

--no-launch: After run completion, RunView.py will open the HTML output using the system's default browser. --no-launch turns off this behavior.

--keep-temp-files: After generating the HTML output, RunView.py removes the temporary copy of the project. --keep-temp-files will keep it intact.

#### Other arguments
--verbose: increase verbosity of output during the conversion and run.

## Caveats

- RunView.py does not record the result of expressions in type annotations, since those are lazily evaluated and invoking them at the wrong time may change the behavior. The annotations still work, but they will not appear as events in the HTML file.

- RunView.py does not record interpolated expressions inside template strings. This is because a template string contains the expression code itself, which is changed by the instrumentation. The entire template string will be recorded as a single expresssion.

- RunView.py instruments the project code in a way intended to keep the desired behavior. However, in some cases that would not be possible, and unexpected results or test failures may occur:

    - Code that depends on the state of ```locals()``` and/or ```globals```. RunView.py injects temporary variables and functions to the code that change the status of those dictionaries.
    - Code using validation tools like mypy or pydantic. RunView.py's temporary variables and functions are not annotated and may trigger an error.
    - Code inspecting itself (e.g., using the ```ast``` package). If your code uses other Python code as test data, make sure to exclude that test data from analysis so that it doesn't get modified.
    - Objects whose ```__str__``` dunder method triggers logic other than producing a string. RunView.py uses string conversion in real time, assuming it doesn't cause any internal state changes.
    - Objects whose ```__iter__``` dunder method triggers state changes. RunView.py uses iterates over some data structures, such as lists and tuples, to produce recorded values.
    - Named expressions ("walrus" operators), such as: (x := y) present a unique challenge to process, since they embody both an assignment and an expression. Other expressions that contain named expressions will be executed correctly. However, they may be recorded only partially, depending on how the named expression is used.

Note that if only one (or some) of the files in the project have any of the above features that may fail, those files can be specifically excluded from analysis using --exclude-code, as described above. The rest of the project should work without a problem.

## Feedback

mayugasoftware@gmail.com
