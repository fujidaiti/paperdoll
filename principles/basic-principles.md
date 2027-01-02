# How to make good changes

Read these common principles for making additions or changes to this system.
Here, the current elements and descriptions that make up this system in general,
such as design, documentation, implementation, and tests, are called artifacts.

## Always aim for the best

Can you explain a rational reason for choosing that approach? What matters most
is to seek the best way to realize the requirements without clinging to means or
conventions. Minimizing the diff is not necessarily correct.

Following precedent without reason is not acceptable. As long as it does not
grossly exceed the scope of the task, also consider changing or deleting the
current artifacts. However, an exception applies when the approach itself is an
established rule or a requirement of the task.

## Less is more

Always think with YAGNI in mind. Is that "addition" really needed now, or is it
known that it will be needed in the future? If both answers are No, it should
not be added.

Here, "addition" refers to any increase in artifacts, such as features, options,
flow branches, explanatory text, modules, directories, files, and test cases.
Abstraction, commonization, generalization, and subdivision also count as
"additions", in the sense that they increase rules, dependencies, and cognitive
load.

An example of what should be considered for deletion is excessive consideration
of rare, low-importance cases. If covering 100% of possible cases is a
requirement, that is different; otherwise, it should be deleted.
