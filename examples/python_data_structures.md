# Exploring Python Data Structures

This example showcases using RunView.py to browse and understand the data used in Python code.
It uses a simple example from [algorithms](https://github.com/keon/algorithms) (v1.0.1), a popular package with Python implementations of various algorithms and data structures.

Download and extract the package. You may need to change the path to the project root if not running directly from where you extracted it.
We will focus on the array-related algorithms. We will only include the code relevant to that in our analysis, and only run the test for that functionality.

```$ runview --detailed --project-root ./algorithms/ --output-file algorithms.html --include-code algorithms/array -m unittest tests/test_array.py```

```--include-codes``` limit the analysis to the portion of the code we are interested in. Only that portion gets instrumented for recording events.
We also restrict the testing to include only ```tests/test_array.py``` because it is the only test that exercises the array functions we are exploring.

Navigate to the file ```top_1.py``` in ```algorithms/array```. You will see the code in with all the events that occurred during the test run highlighted in bold font.

<img src="screenshots/python_data_structures/top_1.png" width="75%" />

This function find the most frequently occurring value(s) in an array. Click on ```array``` in line 33. ```array``` is the function input passed into the function from the test, which functions here as the iterator in a for loop.
Clicking it will open a table that shows the two instances of this **get** event, with the values the were obtained from ```array``` in each instance.

<img src="screenshots/python_data_structures/array.png" width="50%" />

This function works by populating a dictionary with the number of occurrences of each item in the array. Each value in the array is used as a key and mapped to a number of occurrences.
Click on ```frequency``` in line 34 to see the progression of this dictionary as it gets populated.

<img src="screenshots/python_data_structures/frequency.png" width="50%" />

Now click on ```frequency.values()``` in line 39. Make sure you click on the parentheses to capture the call event and not the dict or function references.
Note that in the events table, the data type is indicated as ```dict_values``` but no value is shown.

<img src="screenshots/python_data_structures/values_missing.png" width="50%" />

A similar thing happens when clicking on ```frequency.items()``` in line 42.
This is because RunView.py, by default, only records values from primitive data types (int, float, string, bool) and lists, tuples, sets or dicts containing primitive types.
However, you can enable recording of values from other data types using the ```--data-types``` argument. Rerun the analysis:

```$ runview --detailed --project-root ./algorithms/ --output-file algorithms_with_data_types.html --include-code algorithms/array --data-types dict_values,dict_items -m unittest tests/test_array.py```

Open the new file, navigate to the same place and click on ```frequency.values()```. You will now see the values displayed fully in the table.

<img src="screenshots/python_data_structures/values.png" width="50%" />

Click on ```frequency.items()```. This will show you the pairs of values and their respective numbers of occurrences. It's easy to see that the most frequently occurring values are 1 and 2 in the first array and 23 in the second array.

<img src="screenshots/python_data_structures/items.png" width="70%" />

Finally, click on ```result``` in line 46 to see the return values.

<img src="screenshots/python_data_structures/result.png" width="50%" />




