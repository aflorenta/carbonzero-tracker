import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import '../../domain/entities/activity.dart';
import '../bloc/activity_bloc.dart';

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  final _formKey = GlobalKey<FormState>();
  String _type = 'car_travel';
  double _distance = 0.0;
  final String _userId = 'user-1';

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('CarbonZero Mobile')),
      body: BlocListener<ActivityBloc, ActivityState>(
        listener: (context, state) {
          if (state is ActivityRecorded) {
            ScaffoldMessenger.of(context).showSnackBar(
              const SnackBar(content: Text('Activity Recorded!')),
            );
            // Reset form could happen here
          } else if (state is ActivityError) {
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(content: Text('Error: ${state.message}')),
            );
          }
        },
        child: Padding(
          padding: const EdgeInsets.all(16.0),
          child: Form(
            key: _formKey,
            child: Column(
              children: [
                DropdownButtonFormField<String>(
                  value: _type,
                  items: const [
                    DropdownMenuItem(value: 'car_travel', child: Text('Car Travel')),
                    DropdownMenuItem(value: 'flight', child: Text('Flight')),
                    DropdownMenuItem(value: 'public_transport', child: Text('Public Transport')),
                  ],
                  onChanged: (val) => setState(() => _type = val!),
                  decoration: const InputDecoration(labelText: 'Activity Type'),
                ),
                TextFormField(
                  decoration: const InputDecoration(labelText: 'Distance (km)'),
                  keyboardType: TextInputType.number,
                  validator: (value) {
                    if (value == null || double.tryParse(value) == null) {
                      return 'Please enter a valid number';
                    }
                    return null;
                  },
                  onSaved: (value) => _distance = double.parse(value!),
                ),
                const SizedBox(height: 20),
                BlocBuilder<ActivityBloc, ActivityState>(
                  builder: (context, state) {
                    if (state is ActivityLoading) {
                      return const CircularProgressIndicator();
                    }
                    return ElevatedButton(
                      onPressed: () {
                        if (_formKey.currentState!.validate()) {
                          _formKey.currentState!.save();
                          context.read<ActivityBloc>().add(
                            RecordActivityEvent(Activity(
                              userId: _userId,
                              type: _type,
                              distance: _distance,
                            )),
                          );
                        }
                      },
                      child: const Text('Record Activity'),
                    );
                  },
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
