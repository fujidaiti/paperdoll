import 'package:material_ui/material_ui.dart';
import 'package:paperdoll/core/ui/tokens/app_colors.dart';
import 'package:paperdoll/core/ui/tokens/app_radii.dart';
import 'package:paperdoll/core/ui/tokens/app_spacing.dart';
import 'package:paperdoll/core/ui/tokens/app_text_styles.dart';
import 'package:paperdoll/core/ui/widgets/gap.dart';

/// Tells the user that a newer issue than the one on screen is out; tapping it
/// swaps the newer issue in.
class const NewerIssueBanner({required final VoidCallback onTap, super.key})
    extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final style = textLabel.copyWith(color: colorAccent);
    return Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: spacingMd,
        vertical: spacingSm,
      ),
      child: Material(
        color: colorAccent.withValues(alpha: 0.08),
        borderRadius: borderRadiusCard,
        child: InkWell(
          onTap: onTap,
          borderRadius: borderRadiusCard,
          child: Padding(
            padding: const EdgeInsets.all(spacingMd),
            child: Row(
              children: [
                const Icon(Icons.fiber_new_outlined, color: colorAccent),
                const Gap(spacingSm),
                Expanded(child: Text('A new edition is out', style: style)),
                Text('Show', style: style),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
